//go:build !windows

package proc

import (
	"os"
	"syscall"
)

// Alive reports whether pid names a process this user can signal and that
// has not ended: a zombie, which signal 0 still reaches until its parent
// reaps it, is not alive where the system says so (I-0299).
func Alive(pid int) bool {
	if pid <= 0 {
		return false
	}
	p, err := os.FindProcess(pid)
	if err != nil || p.Signal(syscall.Signal(0)) != nil {
		return false
	}
	_, _, ended, err := process(pid)
	return err != nil || !ended
}

// Started is when pid started as the system counts it, which no two
// processes of one boot share with one PID: 0 where it is not known.
func Started(pid int) int64 {
	_, at, _, err := process(pid)
	if err != nil {
		return 0
	}
	return at
}

// LeadsSession reports whether pid is the leader of its own session, as a
// process started in a session of its own is.
func LeadsSession(pid int) bool {
	sid, _, _, err := process(pid)
	return err == nil && sid == pid
}
