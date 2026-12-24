//go:build !unix

package local

import (
	"os/exec"
	"time"
)

func control(cmd *exec.Cmd) { cmd.WaitDelay = 2 * time.Second }
