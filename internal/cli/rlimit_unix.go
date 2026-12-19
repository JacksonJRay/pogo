//go:build unix

package cli

import "golang.org/x/sys/unix"

// bestEffortDisableCoreDump asks the OS not to write a core file and, on
// Linux, disables ptrace attachment by marking the process non-dumpable.
func bestEffortDisableCoreDump() {
	var r unix.Rlimit
	_ = unix.Setrlimit(unix.RLIMIT_CORE, &r)
	bestEffortDisablePtrace()
}
