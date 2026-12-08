//go:build windows

package proc

// Alive cannot probe with a signal on Windows; the fresh status
// file is the evidence there.
func Alive(pid int) bool { return pid > 0 }

// Started is not known on Windows.
func Started(int) int64 { return 0 }
