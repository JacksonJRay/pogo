//go:build linux

package passphrase

import (
	"os"
	"strconv"
	"strings"
)

// hasAgentAncestor walks up /proc/<pid>/stat up to 10 levels to detect when
// Pogo was launched from inside an agent TUI (codex, opencode, grok, agy,
// claude, aider) even if the TUI did not export a custom marker env var.
func hasAgentAncestor() bool {
	pid := os.Getppid()
	for hop := 0; hop < 10 && pid > 1; hop++ {
		comm, ppid, ok := readProcStat(pid)
		if !ok {
			return false
		}
		if isAgentProcessName(comm) {
			return true
		}
		if ppid == pid {
			return false
		}
		pid = ppid
	}
	return false
}

func readProcStat(pid int) (comm string, ppid int, ok bool) {
	raw, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return "", 0, false
	}
	s := string(raw)
	open := strings.IndexByte(s, '(')
	close := strings.LastIndexByte(s, ')')
	if open < 0 || close <= open || close+2 >= len(s) {
		return "", 0, false
	}
	comm = s[open+1 : close]
	fields := strings.Fields(s[close+2:])
	// fields[0] is state, fields[1] is ppid
	if len(fields) < 2 {
		return comm, 0, false
	}
	ppid, err = strconv.Atoi(fields[1])
	if err != nil {
		return comm, 0, false
	}
	return comm, ppid, true
}
