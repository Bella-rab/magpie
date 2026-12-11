//go:build !windows

package plugin

// pidAliveWindows has no use off Windows: pidAlive answers with a signal
// there. It is defined so pidAlive compiles on every system.
func pidAliveWindows(pid int) bool { return true }
