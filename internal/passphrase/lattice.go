package passphrase

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// LatticeLabel is the doctor backend name and stderr helper label when Pogo
// requests a passphrase through Lattice's pkexec-style Web UI modal.
const LatticeLabel = "Lattice"

// LatticeTitle is the default title shown in the Lattice secret prompt modal.
const LatticeTitle = "Pogo Passphrase Request"

// latticeEnvActive reports whether this process is running inside a Lattice
// pane or explicitly bound to a Lattice runtime.
func latticeEnvActive() bool {
	if os.Getenv("LATTICE_ENV") == "1" {
		return true
	}
	for _, key := range []string{
		"LATTICE_BUS_SOCKET",
		"LATTICE_RUNTIME_DIR",
		"LATTICE_PANE_ID",
		"LATTICE_SEAT_ID",
	} {
		if strings.TrimSpace(os.Getenv(key)) != "" {
			return true
		}
	}
	return false
}

// latticeAvailable reports whether Lattice Web UI can show a pkexec-style
// secret prompt for this process. An empty reason means Lattice is not active
// in this environment, so callers omit it from Checked:.
func latticeAvailable() (bool, string) {
	if !latticeEnvActive() {
		return false, ""
	}
	bin, err := exec.LookPath("lattice")
	if err != nil {
		return false, "lattice program not found"
	}
	ctx, cancel := contextWithTimeout(dialTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "secret-prompt", "--status")
	prepareCommand(cmd)
	cmd.Stdin = nil
	err = cmd.Run()
	if err == nil {
		return true, ""
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		if exitErr.ExitCode() == 2 {
			return false, "Lattice Web UI has no active viewer"
		}
	}
	return false, "Lattice bus socket is not reachable"
}

func latticeKindString(kind PromptKind) string {
	switch kind {
	case KindNew:
		return "new"
	case KindConfirm:
		return "confirm"
	default:
		return "open"
	}
}

// askLattice invokes `lattice secret-prompt` so the Lattice Web UI shows a
// pkexec-style masked modal and delivers the passphrase directly back to Pogo
// over Lattice's private local Unix socket, never touching any pane PTY.
func askLattice(prompt, file string, kind PromptKind) ([]byte, error) {
	bin, err := exec.LookPath("lattice")
	if err != nil {
		return nil, errNotStarted
	}
	hint, line := ovisLines(prompt, file, kind)
	promptText := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(line), ":"))
	if promptText == "" {
		promptText = strings.TrimSpace(withFile(prompt, file))
	}
	wait := dialogTimeout()
	secs := int(wait / time.Second)
	if secs < 1 {
		secs = 1
	}

	args := []string{
		"secret-prompt",
		"--title", LatticeTitle,
		"--program", "pogo",
		"--kind", latticeKindString(kind),
		"--prompt", promptText,
		"--timeout", strconv.Itoa(secs),
		"--require-viewer",
	}
	if strings.TrimSpace(hint) != "" {
		args = append(args, "--hint", strings.TrimSpace(hint))
	}
	if cleanFile := strings.TrimSpace(file); cleanFile != "" {
		args = append(args, "--file", cleanFile)
	}

	fmt.Fprintf(os.Stderr, "Asking for the passphrase with %s\n", LatticeLabel)
	fmt.Fprintf(os.Stderr, "Lattice Web UI shows a masked secret prompt for this request.\n")
	debug("using Lattice Web UI secret prompt")

	ctx, cancel := contextWithTimeout(wait + 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	prepareCommand(cmd)
	cmd.Stdin = nil
	var stdout, stderr capBuffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()
	defer stdout.wipe()
	defer stderr.wipe()

	if timedOut(ctx) {
		return nil, &PromptTimeoutError{What: LatticeLabel, Wait: wait}
	}
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) || isExecStartFailure(err) {
			return nil, errNotStarted
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			switch exitErr.ExitCode() {
			case 1:
				return nil, ErrCancelled
			case 124:
				return nil, &PromptTimeoutError{What: LatticeLabel, Wait: wait}
			case 2, 3:
				return nil, errNotStarted
			}
		}
		return nil, errNotStarted
	}
	if stdout.tooLong {
		return nil, ErrTooLong
	}
	return decodePassphrase(stdout.bytes())
}
