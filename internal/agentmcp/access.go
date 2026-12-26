//go:build darwin || linux

package agentmcp

import (
	"errors"
	"net"
	"os"
	"syscall"
)

func owned(info os.FileInfo) bool { return info.Sys().(*syscall.Stat_t).Uid == uint32(os.Geteuid()) }
func stale(err error) bool        { return errors.Is(err, syscall.ECONNREFUSED) }
func exclusive(dir *os.File) bool {
	return syscall.Flock(int(dir.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) == nil
}
func sameUser(c *net.UnixConn) bool {
	raw, err := c.SyscallConn()
	if err != nil {
		return false
	}
	ok := false
	err = raw.Control(func(fd uintptr) { ok = peer(int(fd), uint32(os.Geteuid())) })
	return err == nil && ok
}
