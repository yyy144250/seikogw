package agentmcp

import "golang.org/x/sys/unix"

func peer(fd int, uid uint32) bool {
	cred, err := unix.GetsockoptXucred(fd, unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
	return err == nil && cred.Uid == uid
}
