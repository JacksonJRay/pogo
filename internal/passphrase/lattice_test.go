package passphrase

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLatticeSubmitCancelTimeoutAndFallback(t *testing.T) {
	dir := quietEnv(t)
	t.Cleanup(SetPromptTimeoutsForTest(time.Second, 2*time.Second))

	// Submit path: status returns 0, prompt logs args and prints passphrase
	logFile := filepath.Join(dir, "args.log")
	writeExec(t, dir, "lattice", `#!/bin/sh
if [ "$1" = "secret-prompt" ] && [ "$2" = "--status" ]; then
  echo '{"ok":true,"viewers":1,"pending":0}'
  exit 0
fi
printf '%s\n' "$@" > `+shSingle(logFile)+`
echo 'lattice secret passphrase 42'
exit 0
`)
	t.Setenv("LATTICE_ENV", "1")
	t.Setenv("LATTICE_RUNTIME_DIR", dir)

	diag := Diagnose()
	if !diag.Available || diag.Backend != LatticeLabel {
		t.Fatalf("expected Lattice diagnosis, got %+v", diag)
	}

	got, err := Acquire(Source{File: ".env.prod", Kind: KindCurrent})
	if err != nil {
		t.Fatalf("Acquire via Lattice failed: %v", err)
	}
	if !bytes.Equal(got, []byte("lattice secret passphrase 42")) {
		t.Fatalf("got %q", got)
	}
	logged, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("read args log: %v", err)
	}
	argsText := string(logged)
	for _, want := range []string{"secret-prompt", "--program", "pogo", "--kind", "open", "--file", ".env.prod", "--require-viewer"} {
		if !strings.Contains(argsText, want) {
			t.Fatalf("expected %q in lattice args:\n%s", want, argsText)
		}
	}

	// Cancel path (exit 1): must stop immediately with ErrCancelled (never fall through)
	writeExec(t, dir, "lattice", `#!/bin/sh
if [ "$1" = "secret-prompt" ] && [ "$2" = "--status" ]; then exit 0; fi
exit 1
`)
	if _, err := Acquire(Source{File: ".env.enc"}); !errors.Is(err, ErrCancelled) {
		t.Fatalf("expected ErrCancelled on exit 1, got %v", err)
	}

	// Timeout path (exit 124): must stop immediately with PromptTimeoutError
	writeExec(t, dir, "lattice", `#!/bin/sh
if [ "$1" = "secret-prompt" ] && [ "$2" = "--status" ]; then exit 0; fi
exit 124
`)
	_, err = Acquire(Source{File: ".env.enc"})
	var timed *PromptTimeoutError
	if !errors.As(err, &timed) || timed.What != LatticeLabel {
		t.Fatalf("expected PromptTimeoutError(Lattice), got %v", err)
	}

	// No-viewer path (status exit 2): Diagnose reports no viewer and falls through cleanly
	writeExec(t, dir, "lattice", `#!/bin/sh
if [ "$1" = "secret-prompt" ] && [ "$2" = "--status" ]; then exit 2; fi
exit 2
`)
	diag = Diagnose()
	if diag.Available {
		t.Fatalf("expected unavailable when 0 viewers and no fallback, got %+v", diag)
	}
	if !strings.Contains(diag.Report(), "Lattice Web UI has no active viewer") {
		t.Fatalf("expected no-viewer note in doctor report:\n%s", diag.Report())
	}
}

func TestLatticeWinsOverHerdrAndFallsBackWhenNoViewer(t *testing.T) {
	dir := quietEnv(t)
	t.Cleanup(SetPromptTimeoutsForTest(time.Second, 2*time.Second))

	writeExec(t, dir, "herdr", "#!/bin/sh\nexit 0\n")
	writeExec(t, dir, "lattice", `#!/bin/sh
if [ "$1" = "secret-prompt" ] && [ "$2" = "--status" ]; then exit 0; fi
echo 'from-lattice'
exit 0
`)
	t.Setenv("LATTICE_ENV", "1")
	t.Setenv("HERDR_ENV", "1")
	t.Setenv("HERDR_PANE_ID", "w1:p1")

	// When Lattice has an active viewer, Lattice wins over Herdr
	if diag := Diagnose(); !diag.Available || diag.Backend != LatticeLabel {
		t.Fatalf("expected Lattice to take priority over Herdr, got %+v", diag)
	}

	// When Lattice has 0 viewers, fallback reaches Herdr/Ovis cleanly
	writeExec(t, dir, "lattice", `#!/bin/sh
exit 2
`)
	diag := Diagnose()
	if !diag.Available || diag.Backend != HerdrLabel {
		t.Fatalf("expected fallback to Herdr when Lattice has no viewer, got %+v", diag)
	}
	if !strings.Contains(diag.Report(), "Lattice Web UI has no active viewer") {
		t.Fatalf("expected Lattice check line before Herdr fallback:\n%s", diag.Report())
	}
}

func TestAgentTUIBubblingForCodexAgyOpencodeGrokAndAncestor(t *testing.T) {
	dir := quietEnv(t)
	t.Cleanup(SetPromptTimeoutsForTest(time.Second, 2*time.Second))

	writeExec(t, dir, "lattice", `#!/bin/sh
if [ "$1" = "secret-prompt" ] && [ "$2" = "--status" ]; then exit 0; fi
echo 'from-lattice'
exit 0
`)
	t.Setenv("LATTICE_ENV", "1")

	// Normal human shell (no agent marker, ancestor check off) -> stays on terminal
	if useOutOfBandInsteadOfTerminal() {
		t.Fatal("normal human shell should not force out-of-band")
	}

	// Each agent TUI marker triggers out-of-band bubbling to Lattice
	for _, envKey := range []string{
		"ANTIGRAVITY_AGENT",
		"GROK_SESSION_ID",
		"CODEX_THREAD_ID",
		"OPENCODE",
		"CLAUDECODE",
	} {
		t.Run(envKey, func(t *testing.T) {
			t.Setenv(envKey, "1")
			if !useOutOfBandInsteadOfTerminal() {
				t.Fatalf("expected %s to bubble out-of-band to Lattice", envKey)
			}
			// POGO_FORCE_TERMINAL=1 always overrides
			t.Setenv("POGO_FORCE_TERMINAL", "1")
			if useOutOfBandInsteadOfTerminal() {
				t.Fatalf("expected POGO_FORCE_TERMINAL=1 to override %s", envKey)
			}
		})
	}

	// Ancestor process detection also triggers bubbling even without env markers
	t.Run("ancestor_process", func(t *testing.T) {
		oldFn := ancestorAgentFn
		t.Cleanup(func() { ancestorAgentFn = oldFn })
		t.Cleanup(SetAncestorAgentCheckForTest(false))
		ancestorAgentFn = func() bool { return true }
		if !useOutOfBandInsteadOfTerminal() {
			t.Fatal("expected agent ancestor process to bubble out-of-band")
		}
	})

	// Herdr/Ovis bubbling inside an agent TUI when Lattice is not active
	t.Run("herdr_ovis_in_agent", func(t *testing.T) {
		t.Setenv("LATTICE_ENV", "")
		t.Setenv("HERDR_ENV", "1")
		t.Setenv("HERDR_PANE_ID", "w2:p16")
		writeExec(t, dir, "herdr", "#!/bin/sh\nexit 0\n")
		t.Setenv("ANTIGRAVITY_AGENT", "1")
		if !useOutOfBandInsteadOfTerminal() {
			t.Fatal("expected AGY inside Herdr to bubble out-of-band to Ovis/Herdr")
		}
	})

	// Process name matcher checks
	for _, yes := range []string{"codex", "opencode", "grok", "agy", "antigravity", "claude", "codex-cli", "antigravity-server"} {
		if !isAgentProcessName(yes) {
			t.Fatalf("expected %q to match as agent process", yes)
		}
	}
	for _, no := range []string{"bash", "zsh", "fish", "sshd", "lattice", "herdr", "pogo"} {
		if isAgentProcessName(no) {
			t.Fatalf("did not expect %q to match as agent process", no)
		}
	}
}
