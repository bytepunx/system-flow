//go:build windows

package serve

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"

	"github.com/bytepunx/system-flow/flai/internal/proc"
)

// Alive reports whether pid names a process that has not ended (proc.Alive).
func Alive(pid int) bool { return proc.Alive(pid) }

// Owns cannot tell a reused PID on Windows: a live PID is taken as the
// process started.
func Owns(pid int, _ int64) bool { return Alive(pid) }

// Started is when pid started as the system counts it (proc.Started).
func Started(pid int) int64 { return proc.Started(pid) }

// Detach starts cmd in its own process group, without a console.
func Detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000200 | 0x08000000} // CREATE_NEW_PROCESS_GROUP | CREATE_NO_WINDOW
}

// Terminate stops the process; Windows has no gentler signal to send.
func Terminate(pid int) error {
	p, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return p.Kill()
}

// TerminateGroup stops the process and its tree (S-0082): Windows has no
// gentler signal, so this is the same as KillGroup.
func TerminateGroup(pid int) error { return KillGroup(pid) }

// KillGroup forces the process and everything it spawned to stop.
func KillGroup(pid int) error {
	return exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(pid)).Run()
}
