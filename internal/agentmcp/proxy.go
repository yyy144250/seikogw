package agentmcp

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"os"
	"time"

	"github.com/yyy144250/seikogw/internal/agentdata"
)

// One stdio process dials exactly once. It cannot silently reattach when the
// desktop restarts or the user changes a permission.
type proxy struct {
	c      net.Conn
	in     *bufio.Reader
	serial chan struct{}
}

func connect(dir string) (*proxy, error) {
	if !privateDir(dir) {
		return nil, unavailable
	}
	path := endpoint(dir)
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSocket == 0 || info.Mode().Perm() != 0600 || !owned(info) {
		return nil, unavailable
	}
	c, err := net.DialTimeout("unix", path, 2*time.Second)
	if err != nil {
		return nil, unavailable
	}
	if !sameUser(c.(*net.UnixConn)) {
		c.Close()
		return nil, unavailable
	}
	return &proxy{c, bufio.NewReaderSize(c, 64<<10), make(chan struct{}, 1)}, nil
}

func (p *proxy) call(ctx context.Context, q query) (json.RawMessage, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	select {
	case p.serial <- struct{}{}:
		defer func() { <-p.serial }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Losing a response destroys framing. Fail closed and require a reconnect.
	stop := context.AfterFunc(ctx, func() { p.c.Close() })
	defer stop()
	deadline, _ := ctx.Deadline()
	p.c.SetDeadline(deadline)
	if json.NewEncoder(p.c).Encode(q) != nil {
		p.c.Close()
		return nil, unavailable
	}
	raw, err := p.in.ReadSlice('\n')
	var result response
	if err != nil || json.Unmarshal(raw, &result) != nil {
		p.c.Close()
		return nil, unavailable
	}
	if result.Expired {
		return nil, agentdata.ErrReference
	}
	if len(result.Data) == 0 {
		return nil, unavailable
	}
	return result.Data, nil
}

func Run(ctx context.Context) error {
	dir, err := Directory()
	if err != nil {
		return err
	}
	p, err := connect(dir)
	if err != nil {
		return err
	}
	defer p.c.Close()
	return runStdio(ctx, p.call)
}
