// Package proc tells whether a process runs, and when it started, from its
// PID, for flai serve and for the commands that read what flai serve's
// processes left behind. It imports nothing of flai's, so any package may.
package proc

// StillRuns reports whether process pid, started at start, still runs: alive,
// and started then. A start that is not known, on either side, is taken as
// the same.
func StillRuns(pid int, start int64) bool {
	if !Alive(pid) {
		return false
	}
	at := Started(pid)
	return start == 0 || at == 0 || at == start
}
