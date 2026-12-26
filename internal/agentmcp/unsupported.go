//go:build !darwin && !linux

package agentmcp

import (
	"net"
	"os"
)

func owned(os.FileInfo) bool      { return false }
func stale(error) bool            { return false }
func exclusive(*os.File) bool     { return false }
func sameUser(*net.UnixConn) bool { return false }
