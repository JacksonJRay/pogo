package passphrase

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

// promptCoverage is appended to doctor output so the same check is obviously
// the one init, edit, run, encrypt, decrypt, keys, convert, and rekey use.
const promptCoverage = " This covers init, edit, run, encrypt, decrypt, keys, convert, and rekey. A new passphrase is asked twice through this backend. rekey asks for the current passphrase, checks that it decrypts, and only then asks for the new one twice."

// Diagnosis is what `pogo doctor` prints. It does not ask for a passphrase.
type Diagnosis struct {
	Available bool
	// Backend is "terminal", "POGO_ASKPASS", "editor prompt", a helper label, or "none".
	Backend string
	Detail  string
	Checks  []string
}

// Diagnose reports which backend would be used. It does not run a helper and
// it does not POST to the editor, so nothing is shown to the person.
func Diagnose() Diagnosis {
	if term.IsTerminal(int(os.Stdin.Fd())) && !useOutOfBandInsteadOfTerminal() {
		debug("stdin is a terminal; the echo-off prompt will be used")
		detail := "Pogo will ask on this terminal with echo off and wait until you type or press Ctrl-C."
		if ttyTimeout() > 0 {
			detail = "Pogo will ask on this terminal with echo off and stop after POGO_TTY_TIMEOUT."
		}
		return Diagnosis{
			Available: true,
			Backend:   "terminal",
			Detail:    detail + promptCoverage,
		}
	}
	terminalFallback := term.IsTerminal(int(os.Stdin.Fd()))
	if terminalFallback {
		debug("agent owns the terminal; asking out of band")
	} else {
		debug("stdin is not a terminal")
	}
	var checks []string
	note := func(msg string) {
		checks = append(checks, msg)
		debug(msg)
	}
	if os.Getenv("TMUX") != "" || os.Getenv("STY") != "" {
		debug("tmux or screen is set; using the environment this process inherited")
	}

	if path, skip := askpassProgram(); path == "" {
		note(skip)
	} else {
		return Diagnosis{
			Available: true,
			Backend:   "POGO_ASKPASS",
			Detail:    "Pogo will run " + pathBase(path) + " and read one line from its stdout. An agent runs `pogo run -- <command>` with no key flags and tells the person to answer that program. Do not collect the passphrase." + promptCoverage,
			Checks:    checks,
		}
	}

	if sock, skip := resolveEditorSocket(); sock == "" {
		note(skip)
	} else if err := probeEditorSocket(sock); err != nil {
		if skipped, ok := err.(*editorSkip); ok {
			note(skipped.reason)
		} else {
			note("editor socket connection refused")
		}
	} else {
		debug("editor socket is present")
		return Diagnosis{
			Available: true,
			Backend:   "editor prompt",
			Detail:    "Pogo will ask in the editor, in the box at the top of the window. code-server and VS Code show Pogo's prompt. Cursor titles the box with the file name. An agent runs `pogo run -- <command>` with no key flags and tells the person to watch for that box. Do not collect the passphrase." + promptCoverage,
			Checks:    checks,
		}
	}

	if ok, skip := latticeAvailable(); ok {
		debug("Lattice Web UI secret prompt is available")
		return Diagnosis{
			Available: true,
			Backend:   LatticeLabel,
			Detail:    "Pogo will bubble a masked secret prompt to Lattice Web UI and receive the passphrase over Lattice's private local socket, never touching the terminal or AI agent. An agent runs `pogo run -- <command>` with no key flags and tells the person to answer the Lattice prompt. Do not collect the passphrase." + promptCoverage,
			Checks:    checks,
		}
	} else if skip != "" {
		note(skip)
	}

	if ok, skip := herdrAvailable(); ok {
		debug("Herdr pane prompt is available")
		return Diagnosis{
			Available: true,
			Backend:   HerdrLabel,
			Detail:    "Pogo will open a Herdr pane and ask there. Ovis shows a masked Password or PIN field for that pane. An agent runs `pogo run -- <command>` with no key flags and tells the person to answer that field. Do not collect the passphrase." + promptCoverage,
			Checks:    checks,
		}
	} else if skip != "" {
		note(skip)
	}

	if ok, skip := macDialogAvailable(); ok {
		debug("macOS dialog is available")
		return Diagnosis{
			Available: true,
			Backend:   MacDialogLabel,
			Detail:    "Pogo will ask with a macOS dialog titled \"" + MacDialogTitle + "\". An agent runs `pogo run -- <command>` with no key flags and tells the person to watch for that window. Do not collect the passphrase." + promptCoverage,
			Checks:    checks,
		}
	} else if skip != "" {
		note(skip)
	}
	if terminalFallback {
		debug("stdin is a terminal; the echo-off prompt will be used")
		detail := "Pogo will ask on this terminal with echo off and wait until you type or press Ctrl-C."
		if ttyTimeout() > 0 {
			detail = "Pogo will ask on this terminal with echo off and stop after POGO_TTY_TIMEOUT."
		}
		return Diagnosis{
			Available: true,
			Backend:   "terminal",
			Detail:    detail + promptCoverage,
			Checks:    checks,
		}
	}

	if ok, skip := displayDecision(); !ok {
		note(skip)
		return Diagnosis{Backend: "none", Checks: checks}
	}
	helpers := findHelpers()
	if len(helpers) == 0 {
		note("no desktop askpass found")
		return Diagnosis{Backend: "none", Checks: checks}
	}
	var chosen *foundHelper
	for i := range helpers {
		if reason := helperBlock(helpers[i]); reason != "" {
			note(reason)
			continue
		}
		chosen = &helpers[i]
		break
	}
	if chosen == nil {
		return Diagnosis{Backend: "none", Checks: checks}
	}
	h := *chosen
	debug("display is set; desktop helper " + h.label)
	return Diagnosis{
		Available: true,
		Backend:   h.label,
		Detail:    "Pogo will ask with " + h.label + ". An agent runs `pogo run -- <command>` with no key flags and tells the person to watch for that dialog. Do not collect the passphrase." + promptCoverage,
		Checks:    checks,
	}
}

// Report is the text `pogo doctor` writes to stdout.
func (d Diagnosis) Report() string {
	if !d.Available {
		return FormatNoPrompt(d.Checks) + "\n" + strings.TrimSpace(promptCoverage) + "\n"
	}
	var b []byte
	b = fmt.Appendf(b, "backend: %s\n%s\n", d.Backend, d.Detail)
	if len(d.Checks) > 0 {
		b = append(b, "Checked:\n"...)
		for _, c := range d.Checks {
			b = append(b, "  "...)
			b = append(b, c...)
			b = append(b, '\n')
		}
	}
	return string(b)
}

func pathBase(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			return path[i+1:]
		}
	}
	return path
}
