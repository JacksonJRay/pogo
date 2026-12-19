//go:build linux

package cli

import "golang.org/x/sys/unix"

func bestEffortDisablePtrace() {
	_ = unix.Prctl(unix.PR_SET_DUMPABLE, 0, 0, 0, 0)
}
