//go:build windows

package plugin

import (
	"errors"

	"golang.org/x/sys/windows"
)

// stillActive is what GetExitCodeProcess answers for a process that runs.
const stillActive = 259

// pidAliveWindows is pidAlive on Windows: a pid runs while it can be opened
// and its exit code is STILL_ACTIVE. A process that exited can still be
// opened while a handle to it is held, so the exit code is read too. A pid
// nothing runs holds no lock; one this process may not ask about is taken as
// alive, so a lock is never taken from a live holder. Reading an exited pid
// as alive held a move for the full renewLockStale minute (#9783).
func pidAliveWindows(pid int) bool {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return errors.Is(err, windows.ERROR_ACCESS_DENIED)
	}
	defer windows.CloseHandle(h)
	var code uint32
	if err := windows.GetExitCodeProcess(h, &code); err != nil {
		return true
	}
	return code == stillActive
}
