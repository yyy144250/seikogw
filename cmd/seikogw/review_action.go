package main

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// Only the owner-selected launcher, checkout and fixed prompt are used. Neither
// a command, a path nor a prompt can be supplied by the other device.
func (d *Desktop) changeReview(permit string, start bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, r := range d.runs {
		p := r.review
		if p == nil || p.ID != permit {
			continue
		}
		if !start {
			if p.cancel == nil {
				return errors.New("审查未运行")
			}
			p.cancel()
			return nil
		}
		if p.status != "" || r.paused() || r.tracker.Current().Used >= r.tracker.Current().Limit {
			return errors.New("已启动或任务不可用")
		}
		_, rev, e := checkoutRevision(p.Root)
		if e != nil || rev != p.Revision {
			return errors.New("项目版本已变化")
		}
		b, e := os.ReadFile(r.launch.path)
		if e != nil || !bytes.Equal(b, r.launch.content) {
			return errors.New("启动器已变化")
		}
		h := &d.devices
		h.mu.Lock()
		var lifetime context.Context
		if h.host != nil {
			lifetime = h.host.ReviewContext(permit)
		}
		h.mu.Unlock()
		if lifetime == nil || lifetime.Err() != nil {
			return errors.New("已撤销")
		}
		home, e := os.MkdirTemp("", "SeikoGW-review-")
		if e != nil {
			return e
		}
		ctx, cancel := context.WithTimeout(lifetime, 15*time.Minute)
		var out reviewOutput
		cmd := checkCommand(ctx, r.launch.path, home, p.Root, "Review Git commit "+rev+" for correctness and test gaps. Do not change files.", &out)
		if e = cmd.Start(); e != nil {
			cancel()
			os.RemoveAll(home)
			return e
		}
		p.status = "运行中"
		p.cancel = cancel
		go func() {
			defer os.RemoveAll(home)
			e := cmd.Wait()
			d.mu.Lock()
			defer d.mu.Unlock()
			p.status = "已退出"
			if ctx.Err() != nil {
				p.status = "已停止"
			} else if e != nil {
				p.status = "执行失败"
			}
			p.result = out.String()
			p.cancel = nil
			cancel()
		}()
		return nil
	}
	return errors.New("审查授权已失效")
}
func (d *Desktop) PeerReview(id string, start bool) error {
	h := &d.devices
	h.mu.Lock()
	l := h.links[id]
	h.mu.Unlock()
	if l == nil || l.Grant.Scope.Review == "" {
		return errors.New("请先配对审查邀请")
	}
	path := "/review/stop"
	if start {
		path = "/review/start"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	res, e := l.Do(ctx, http.MethodPost, path, nil)
	if e != nil {
		return errors.New("无法连接，先刷新确认执行状态")
	}
	defer res.Body.Close()
	if res.StatusCode != 204 {
		return errors.New("请确认版本、任务额度及授权。每份邀请限启动一次")
	}
	return nil
}

// Consume the entire stream so the CLI never blocks on a full output buffer.
type reviewOutput struct {
	buf       bytes.Buffer
	truncated bool
}

func (o *reviewOutput) Write(b []byte) (int, error) {
	n := min(len(b), 8192-o.buf.Len())
	o.buf.Write(b[:n])
	if n < len(b) {
		o.truncated = true
	}
	return len(b), nil
}
func (o *reviewOutput) String() string {
	s := string(bytes.ToValidUTF8(o.buf.Bytes(), nil))
	if o.truncated {
		return s + "…（已截断）"
	}
	return s
}

func checkCommand(ctx context.Context, launcher, home, root, prompt string, out *reviewOutput) *exec.Cmd {
	cmd := exec.CommandContext(ctx, launcher, "exec", "--ephemeral", "--sandbox", "read-only", prompt)

	cmd.Stdout = out
	cmd.WaitDelay = 2 * time.Second
	cmd.Env = []string{"HOME=" + home, "CODEX_HOME=" + home, "PATH=" + os.Getenv("PATH"), "NO_PROXY=127.0.0.1"}
	cmd.Dir = root
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	return cmd
}
