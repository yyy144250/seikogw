package agentmcp

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"time"
)

var unavailable = errors.New("本机 MCP 不可用，请在 SeikoGW 设置中开启并重新连接")

func Directory() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return "", unavailable
	}
	return filepath.Join(home, ".seikogw-mcp"), nil
}

func endpoint(dir string) string { return filepath.Join(dir, "v1.sock") }

func privateDir(dir string) bool {
	info, err := os.Lstat(dir)
	return err == nil && info.IsDir() && info.Mode().Perm() == 0700 && owned(info)
}

func listen(dir string) (*net.UnixListener, *os.File, error) {
	if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
		return nil, nil, unavailable
	}
	if !privateDir(dir) {
		return nil, nil, unavailable
	}
	lock, err := os.Open(dir)
	if err != nil {
		return nil, nil, unavailable
	}
	ok := false
	defer func() {
		if !ok {
			lock.Close()
		}
	}()
	if !exclusive(lock) {
		return nil, nil, errors.New("本机 MCP 已由另一个实例管理或目录不可用")
	}
	path := endpoint(dir)
	if info, err := os.Lstat(path); err == nil {
		if info.Mode()&os.ModeSocket == 0 || !owned(info) {
			return nil, nil, unavailable
		}
		// A crashed instance releases the directory lock but may leave a socket.
		conn, err := net.DialTimeout("unix", path, time.Second)
		if err == nil {
			conn.Close()
			return nil, nil, unavailable
		}
		if !stale(err) || os.Remove(path) != nil {
			return nil, nil, unavailable
		}
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return nil, nil, unavailable
	}
	if os.Chmod(path, 0600) != nil {
		listener.Close()
		return nil, nil, unavailable
	}
	ok = true
	return listener, lock, nil
}
