//go:build !unix

package local

import (
	"os/exec"
	"time"
)

func Control(cmd *exec.Cmd) { cmd.WaitDelay = 2 * time.Second }
