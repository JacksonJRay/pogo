package passphrase

import (
	"os"
	"strings"
)

// ancestorAgentCheckOff disables /proc ancestor inspection in tests so running
// `go test` inside an agent TUI does not affect unrelated test cases.
var ancestorAgentCheckOff bool

// ancestorAgentFn inspects ancestor process names for known agent TUIs.
// Tests replace it to verify ancestor detection deterministically.
var ancestorAgentFn = hasAgentAncestor

// SetAncestorAgentCheckForTest disables or enables ancestor process detection.
func SetAncestorAgentCheckForTest(off bool) func() {
	old := ancestorAgentCheckOff
	ancestorAgentCheckOff = off
	return func() { ancestorAgentCheckOff = old }
}

// agentEnvVars are per-session environment variables set by AI coding agent
// TUIs (Codex, Antigravity/AGY, OpenCode, Grok Build, Claude Code, Cursor,
// Gemini CLI, Aider). Persistent shell settings like GROK_UPDATE_CHANNEL are
// intentionally excluded so normal user shells are never misclassified.
var agentEnvVars = []string{
	"ANTIGRAVITY_AGENT",
	"ANTIGRAVITY_CONVERSATION_ID",
	"ANTIGRAVITY_TRAJECTORY_ID",
	"GROK_SESSION_ID",
	"GROK_CLI",
	"GROK_AGENT",
	"GROK_BUILD",
	"GROK_BUILD_SESSION",
	"CODEX_SANDBOX",
	"CODEX_THREAD_ID",
	"CODEX_CLI",
	"CODEX_CI",
	"CODEX_SESSION_ID",
	"OPENCODE",
	"OPENCODE_SESSION",
	"OPENCODE_CLIENT",
	"CLAUDECODE",
	"CLAUDE_CODE",
	"CLAUDE_CODE_ENTRYPOINT",
	"CURSOR_AGENT",
	"GEMINI_CLI",
	"AIDER",
}

// agentSession reports whether this process was started by an AI agent TUI
// that must never receive the passphrase on its PTY. A person at a normal
// terminal is not one of these, and POGO_FORCE_TERMINAL=1 always overrides.
func agentSession() bool {
	if os.Getenv("POGO_FORCE_TERMINAL") == "1" {
		return false
	}
	if os.Getenv("AGENT") == "1" {
		return true
	}
	for _, key := range agentEnvVars {
		if strings.TrimSpace(os.Getenv(key)) != "" {
			return true
		}
	}
	if !ancestorAgentCheckOff && ancestorAgentFn() {
		return true
	}
	return false
}

// useOutOfBandInsteadOfTerminal reports whether Pogo should bubble the secret
// prompt to an out-of-band UI (Lattice Web UI, Herdr/Ovis, editor, askpass,
// or macOS dialog) even when stdin is a PTY.
func useOutOfBandInsteadOfTerminal() bool {
	if os.Getenv("POGO_FORCE_TERMINAL") == "1" {
		return false
	}
	if os.Getenv("POGO_LATTICE_MODAL") == "1" {
		if ok, _ := latticeAvailable(); ok {
			return true
		}
	}
	if !agentSession() {
		return false
	}
	if path, _ := askpassProgram(); path != "" {
		return true
	}
	if sock, _ := resolveEditorSocket(); sock != "" {
		return true
	}
	if ok, _ := latticeAvailable(); ok {
		return true
	}
	if ok, _ := herdrAvailable(); ok {
		return true
	}
	if ok, _ := macDialogAvailable(); ok {
		return true
	}
	return false
}

// isAgentProcessName reports whether a process comm name belongs to a known
// coding-agent TUI.
func isAgentProcessName(comm string) bool {
	name := strings.ToLower(strings.TrimSpace(comm))
	if name == "" {
		return false
	}
	for _, exact := range []string{
		"codex",
		"opencode",
		"grok",
		"agy",
		"antigravity",
		"claude",
		"aider",
	} {
		if name == exact || strings.HasPrefix(name, exact+"-") {
			return true
		}
	}
	return false
}
