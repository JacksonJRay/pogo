package cli

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

type kvItem struct {
	left  string
	right string
}

type commandDoc struct {
	name     string
	summary  string
	usage    string
	quick    []kvItem
	commands []kvItem
	args     []kvItem
	flags    []kvItem
	examples []kvItem
	notes    []string
	sections []extraSection
	exits    []kvItem
	footer   string
}

type extraSection struct {
	title string
	lines []string
}

func useColor() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	return term.IsTerminal(int(os.Stdout.Fd()))
}

func styleBold(s string, color bool) string {
	if !color {
		return s
	}
	return "\x1b[1m" + s + "\x1b[0m"
}

func styleAccent(s string, color bool) string {
	if !color {
		return s
	}
	return "\x1b[36m" + s + "\x1b[0m"
}

func styleDim(s string, color bool) string {
	if !color {
		return s
	}
	return "\x1b[2m" + s + "\x1b[0m"
}

func render(d commandDoc) string {
	color := useColor()
	var b strings.Builder

	if d.name == "pogo" {
		b.WriteString(styleBold("pogo", color))
		b.WriteString(" — " + d.summary + "\n\n")
	} else {
		b.WriteString(styleBold("pogo "+d.name, color))
		b.WriteString(" — " + d.summary + "\n\n")
	}

	b.WriteString(styleBold("Usage", color) + "\n")
	b.WriteString("  " + styleAccent(d.usage, color) + "\n")

	if len(d.quick) > 0 {
		b.WriteString("\n" + styleBold("Quick start", color) + "\n")
		writeAligned(&b, d.quick, color, true)
	}

	if len(d.commands) > 0 {
		b.WriteString("\n" + styleBold("Commands", color) + "\n")
		writeAligned(&b, d.commands, color, true)
	}

	if len(d.args) > 0 {
		b.WriteString("\n" + styleBold("Arguments", color) + "\n")
		writeAligned(&b, d.args, color, false)
	}

	if len(d.flags) > 0 {
		b.WriteString("\n" + styleBold("Flags", color) + "\n")
		writeAligned(&b, d.flags, color, false)
	}

	if len(d.examples) > 0 {
		b.WriteString("\n" + styleBold("Examples", color) + "\n")
		writeAligned(&b, d.examples, color, true)
	}

	for _, sec := range d.sections {
		b.WriteString("\n" + styleBold(sec.title, color) + "\n")
		for _, line := range sec.lines {
			if line == "" {
				b.WriteString("\n")
				continue
			}
			b.WriteString("  " + line + "\n")
		}
	}

	if len(d.notes) > 0 {
		b.WriteString("\n" + styleBold("Notes", color) + "\n")
		for _, note := range d.notes {
			b.WriteString("  - " + note + "\n")
		}
	}

	if len(d.exits) > 0 {
		b.WriteString("\n" + styleBold("Exit codes", color) + "\n")
		writeAligned(&b, d.exits, color, false)
	}

	if d.footer != "" {
		b.WriteString("\n" + styleDim(d.footer, color) + "\n")
	}

	return b.String()
}

func writeAligned(b *strings.Builder, items []kvItem, color bool, accentLeft bool) {
	width := 0
	for _, it := range items {
		if len(it.left) <= 44 && len(it.left) > width {
			width = len(it.left)
		}
	}
	for _, it := range items {
		if it.right == "" {
			if accentLeft {
				b.WriteString("  " + styleAccent(it.left, color) + "\n")
			} else {
				b.WriteString("  " + it.left + "\n")
			}
			continue
		}
		left := it.left
		if accentLeft {
			left = styleAccent(left, color)
		}
		if len(it.left) > width {
			b.WriteString("  " + left + "\n")
			b.WriteString("  " + strings.Repeat(" ", width+2) + it.right + "\n")
		} else {
			pad := width - len(it.left) + 2
			b.WriteString("  " + left + strings.Repeat(" ", pad) + it.right + "\n")
		}
	}
}

func globalHelp() string {
	return render(commandDoc{
		name:    "pogo",
		summary: "encrypt .env files and inject secrets into commands",
		usage:   "pogo <command> [flags] [arguments]",
		quick: []kvItem{
			{"pogo convert .env", "Encrypt .env into .env.enc (asks to delete; default is to keep)"},
			{"pogo init", "Create and edit a new .env.enc"},
			{"pogo edit", "Edit secrets in your editor and re-encrypt"},
			{"pogo run -- npm start", "Run a command with secrets loaded in memory"},
			{"pogo keys", "List variable names without printing values"},
			{"pogo decrypt .env.enc -o .env", "Write a decrypted copy to a file"},
		},
		commands: []kvItem{
			{"init", "Create a new encrypted env file in your editor"},
			{"edit", "Decrypt, edit in your editor, and re-encrypt"},
			{"run", "Load secrets into memory and exec a command"},
			{"encrypt", "Encrypt a plaintext env file (keeps original)"},
			{"convert", "Encrypt a plaintext env file and offer to remove it"},
			{"decrypt", "Decrypt an env file to stdout or a file"},
			{"keys", "List variable names without printing values"},
			{"rekey", "Re-encrypt an env file with a new passphrase"},
			{"completion", "Generate shell tab-completion scripts (bash, zsh, fish)"},
			{"doctor", "Check passphrase prompt and editor availability"},
			{"docker", "Show the Docker & Compose passphrase guide"},
			{"skill", "Print framework and agent usage notes"},
			{"upgrade", "Update pogo to the latest GitHub release"},
			{"version", "Print the pogo version"},
			{"help", "Show help for pogo or a specific command"},
		},
		flags: []kvItem{
			{"-f, --file PATH", "Encrypted file path (default: .env.enc)"},
			{"--key-env NAME", "Read passphrase from env var (last resort)"},
			{"--key-stdin", "Read passphrase from stdin (pipe or terminal)"},
			{"--allow-short-passphrase", "Allow passphrases under 15 characters on create"},
			{"-h, --help", "Show help for pogo or a command"},
			{"-V, --version", "Print version and exit 0"},
		},
		notes: []string{
			"AES-256-GCM + Argon2id (128 MiB, 4 passes, 4 lanes). Zero telemetry.",
			"Passphrases are never saved to disk (--key-file is disabled by design).",
			"New passphrases require >= 15 characters unless --allow-short-passphrase is set.",
			"Enable tab completion: run `pogo completion` for bash, zsh, or fish setup.",
		},
		exits:  standardExits(),
		footer: "Run `pogo <command> --help` or `pogo help <command>` for detailed command usage.",
	})
}

func helpFor(cmd string) (string, error) {
	docs := map[string]commandDoc{
		"init":       initHelp(),
		"edit":       editHelp(),
		"run":        runHelp(),
		"encrypt":    encryptHelp(),
		"decrypt":    decryptHelp(),
		"keys":       keysHelp(),
		"convert":    convertHelp(),
		"rekey":      rekeyHelp(),
		"completion": completionHelp(),
		"skill":      skillHelp(),
		"help":       helpHelp(),
		"version":    versionHelp(),
		"upgrade":    upgradeHelp(),
		"docker":     dockerHelp(),
		"doctor":     doctorHelp(),
	}
	doc, ok := docs[cmd]
	if !ok {
		return "", unknownCommand(cmd)
	}
	return render(doc), nil
}

func commonKeyFlags() []kvItem {
	return []kvItem{
		{"-f, --file PATH", "Encrypted file path (default: .env.enc)"},
		{"--key-env NAME", "Read passphrase from env var (last resort; visible in /proc)"},
		{"--key-stdin", "Read passphrase from stdin (trims piped input; prompts on TTY)"},
		{"--allow-short-passphrase", "Skip the 15-char minimum on create (rejects blank/whitespace-only)"},
		{"-h, --help", "Show this help page and exit 0"},
	}
}

func standardExits() []kvItem {
	return []kvItem{
		{"0", "Success (for `pogo run`, the child process exit code)"},
		{"1", "Usage error, missing file, cancelled prompt, or command failure"},
		{"2", "Decryption failed (wrong passphrase or corrupted file)"},
		{"3", "Editor exited non-zero or saved invalid env syntax"},
		{"4", "Invalid passphrase (< 15 chars, blank/whitespace-only, or mismatch)"},
		{"10", "Update available (`pogo upgrade --check` only)"},
	}
}

func initHelp() commandDoc {
	return commandDoc{
		name:    "init",
		summary: "create a new encrypted env file and open it in your editor",
		usage:   "pogo init [file] [flags]",
		args: []kvItem{
			{"file", "Encrypted file to create (default: .env.enc; same as -f)"},
		},
		flags: append(commonKeyFlags()[:4],
			kvItem{"--force", "Overwrite an existing destination file"},
			kvItem{"-h, --help", "Show this help page and exit 0"},
		),
		examples: []kvItem{
			{"pogo init", "Create .env.enc using your editor"},
			{"EDITOR=nano pogo init", "Create .env.enc using nano"},
			{"EDITOR=\"code --wait\" pogo init -f .env.prod.enc", "Create a named file in VS Code"},
			{"pogo init --force", "Replace an existing .env.enc"},
		},
		notes: []string{
			"Editor order: $POGO_EDITOR, then $EDITOR, then $VISUAL, then vim.",
			"GUI editors need a wait flag (e.g. `code --wait`, `cursor --wait`).",
			"Temp plaintext is mode 0600 in a 0700 dir (/dev/shm when available) and wiped on exit.",
			"Passphrase is prompted twice on create; short passphrases are much easier to guess.",
		},
		exits: standardExits(),
	}
}

func editHelp() commandDoc {
	return commandDoc{
		name:    "edit",
		summary: "decrypt an env file into your editor and re-encrypt on save",
		usage:   "pogo edit [file] [flags]",
		args: []kvItem{
			{"file", "Encrypted file to edit (default: .env.enc; same as -f)"},
		},
		flags: commonKeyFlags(),
		examples: []kvItem{
			{"pogo edit", "Edit .env.enc in your default editor"},
			{"EDITOR=nano pogo edit", "Edit .env.enc with nano"},
			{"EDITOR=\"code --wait\" pogo edit -f .env.prod.enc", "Edit a named file in VS Code"},
			{"EDITOR=\"vim -n\" pogo edit", "Edit in vim without swap files"},
		},
		notes: []string{
			"Editor order: $POGO_EDITOR, then $EDITOR, then $VISUAL, then vim.",
			"Without a TTY, Pogo can open GUI/remote-CLI editors (`code --wait`, `cursor --wait`).",
			"If the text does not change, the encrypted file is left untouched.",
			"Saved env syntax is validated before re-encrypting; temp file is wiped on exit.",
		},
		exits: standardExits(),
	}
}

func runHelp() commandDoc {
	return commandDoc{
		name:    "run",
		summary: "decrypt secrets in memory and exec a command with them set",
		usage:   "pogo run [file] [flags] -- <command> [args...]",
		args: []kvItem{
			{"file", "Encrypted file before -- (default: .env.enc; same as -f)"},
			{"-- <cmd>", "Required. Program and arguments to execute"},
		},
		flags: []kvItem{
			{"-f, --file PATH", "Encrypted file path (default: .env.enc)"},
			{"--env NAME", "Also load the [NAME] section (overrides top-level keys)"},
			{"--no-override", "Keep existing environment variables instead of overriding"},
			{"--key-env NAME", "Read passphrase from env var (last resort; stripped from child)"},
			{"--key-stdin", "Read passphrase from stdin (turns echo off on TTY, reads one line)"},
			{"--allow-short-passphrase", "Accepted for parity (existing files allow any non-empty passphrase)"},
			{"-h, --help", "Show this help page and exit 0"},
		},
		examples: []kvItem{
			{"pogo run -- npm start", "Run npm start with .env.enc"},
			{"pogo run -f .env.prod.enc -- ./server", "Run with a specific encrypted file"},
			{"pogo run --env production -- go run .", "Load top-level + [production] section"},
			{"op read op://vault/pogo/pass | pogo run --key-stdin -- ./server", "Pipe passphrase from 1Password"},
		},
		notes: []string{
			"Uses exec: Pogo replaces itself so your program keeps PID, TTY, signals, and exit code.",
			"No plaintext file is ever written to disk.",
			"Docker: prefer `docker run -it` or `--key-stdin` (`read -rs` / `op read`) over `--key-env` (visible in `docker inspect`).",
			"Run `pogo docker` or `pogo help docker` for full Docker & Compose recipes.",
		},
		exits: standardExits(),
	}
}

func encryptHelp() commandDoc {
	return commandDoc{
		name:    "encrypt",
		summary: "encrypt a plaintext env file (leaves the original in place)",
		usage:   "pogo encrypt <plaintext> [dest] [flags]",
		args: []kvItem{
			{"plaintext", "Required. Plaintext env file to encrypt"},
			{"dest", "Optional output path (default: .env.enc; same as -o or -f)"},
		},
		flags: []kvItem{
			{"-o, --output PATH", "Encrypted output file path (default: .env.enc)"},
			{"-f, --file PATH", "Encrypted output path (or plaintext path when -o is set)"},
			{"--force", "Overwrite an existing output file"},
			{"--key-env NAME", "Read passphrase from env var (last resort)"},
			{"--key-stdin", "Read passphrase from stdin"},
			{"--allow-short-passphrase", "Skip the 15-char minimum (rejects blank/whitespace-only)"},
			{"-h, --help", "Show this help page and exit 0"},
		},
		examples: []kvItem{
			{"pogo encrypt .env", "Encrypt .env into .env.enc"},
			{"pogo encrypt .env -o .env.prod.enc", "Encrypt .env into a custom output path"},
			{"pogo encrypt .env .env.prod.enc --force", "Overwrite an existing encrypted file"},
		},
		notes: []string{
			"Leaves the plaintext file on disk; delete it manually after verifying.",
			"Prefer `pogo convert` when migrating a project .env file.",
			"New passphrases require >= 15 characters unless --allow-short-passphrase is set.",
		},
		exits: standardExits(),
	}
}

func convertHelp() commandDoc {
	return commandDoc{
		name:    "convert",
		summary: "encrypt a plaintext env file, verify it, and offer to delete the original",
		usage:   "pogo convert <plaintext> [dest] [flags]",
		args: []kvItem{
			{"plaintext", "Required. Plaintext env file to encrypt"},
			{"dest", "Optional encrypted output path (default: .env.enc; same as -o or -f)"},
		},
		flags: []kvItem{
			{"-o, --output PATH", "Encrypted output file path (default: .env.enc)"},
			{"-f, --file PATH", "Encrypted output path (or plaintext path when -o is set)"},
			{"--delete-original", "Delete plaintext after verification without prompting"},
			{"--keep-original", "Keep plaintext without prompting"},
			{"--force", "Overwrite an existing destination file"},
			{"--key-env NAME", "Read passphrase from env var (last resort)"},
			{"--key-stdin", "Read passphrase from stdin"},
			{"--allow-short-passphrase", "Skip the 15-char minimum (rejects blank/whitespace-only)"},
			{"-h, --help", "Show this help page and exit 0"},
		},
		examples: []kvItem{
			{"pogo convert .env", "Encrypt .env -> .env.enc and ask to delete .env"},
			{"pogo convert .env -o .env.prod.enc", "Encrypt to a custom output filename"},
			{"pogo convert .env --delete-original", "Encrypt, verify, and remove .env"},
			{"pogo convert .env --keep-original", "Encrypt and keep .env without prompting"},
		},
		notes: []string{
			"Pogo re-reads and verifies the encrypted file before asking `Delete the original <file>? [y/N]` on the controlling terminal.",
			"Default answer is No (keep original); non-TTY runs keep it unless --delete-original is passed.",
			"Deletion is a normal file remove, not a secure wipe.",
			"New passphrases require >= 15 characters unless --allow-short-passphrase is set.",
		},
		exits: standardExits(),
	}
}

func decryptHelp() commandDoc {
	return commandDoc{
		name:    "decrypt",
		summary: "decrypt an env file to stdout or a plaintext destination file",
		usage:   "pogo decrypt [file] [outfile] [flags]",
		args: []kvItem{
			{"file", "Encrypted file to read (default: .env.enc)"},
			{"outfile", "Optional plaintext output path (default: print to stdout; `-` = stdout)"},
		},
		flags: []kvItem{
			{"-f, --file PATH", "Encrypted input file (or output path in `pogo decrypt <enc> -f <out>`)"},
			{"-o, --output PATH", "Write decrypted plaintext to PATH (mode 0600) instead of stdout"},
			{"--env NAME", "Output the merged view for [NAME] instead of raw file"},
			{"--force", "Overwrite an existing output file"},
			{"--key-env NAME", "Read passphrase from env var (last resort)"},
			{"--key-stdin", "Read passphrase from stdin"},
			{"--allow-short-passphrase", "Accepted for parity (existing files allow any non-empty passphrase)"},
			{"-h, --help", "Show this help page and exit 0"},
		},
		examples: []kvItem{
			{"pogo decrypt .env.enc -o .env", "Decrypt .env.enc into a new .env file"},
			{"pogo decrypt .env.prod -o .env.plain", "Decrypt a custom-named file to .env.plain"},
			{"pogo decrypt .env.enc -f .env", "Decrypt .env.enc into .env (shorthand)"},
			{"pogo decrypt -f .env.enc", "Decrypt .env.enc and print to stdout"},
			{"pogo decrypt .env.enc --env production -o .env", "Decrypt merged [production] section"},
		},
		notes: []string{
			"Prefer `pogo run` so secrets stay in memory and are never written to disk.",
			"Prefer `pogo keys` if you only need variable names.",
			"Output files are created with mode 0600 and never overwritten without --force.",
			"Delete any decrypted plaintext file as soon as you are done with it.",
		},
		exits: standardExits(),
	}
}

func keysHelp() commandDoc {
	return commandDoc{
		name:    "keys",
		summary: "list variable names from an encrypted env file without printing values",
		usage:   "pogo keys [file] [flags]",
		args: []kvItem{
			{"file", "Encrypted file to inspect (default: .env.enc; same as -f)"},
		},
		flags: []kvItem{
			{"-f, --file PATH", "Encrypted file path (default: .env.enc)"},
			{"--env NAME", "Print merged variable names for the [NAME] section"},
			{"--key-env NAME", "Read passphrase from env var (last resort)"},
			{"--key-stdin", "Read passphrase from stdin"},
			{"--allow-short-passphrase", "Accepted for parity (existing files allow any non-empty passphrase)"},
			{"-h, --help", "Show this help page and exit 0"},
		},
		examples: []kvItem{
			{"pogo keys", "List all variable names in .env.enc"},
			{"pogo keys -f .env.prod.enc", "List variable names in a custom file"},
			{"pogo keys --env production", "List merged variable names for [production]"},
		},
		notes: []string{
			"Prints one variable name per line to stdout; section headers appear as `[section]`.",
			"Secret values are never printed.",
		},
		exits: standardExits(),
	}
}

func rekeyHelp() commandDoc {
	return commandDoc{
		name:    "rekey",
		summary: "re-encrypt an env file with a new passphrase",
		usage:   "pogo rekey [file] [flags]",
		args: []kvItem{
			{"file", "Encrypted file to rekey (default: .env.enc; same as -f)"},
		},
		flags: []kvItem{
			{"-f, --file PATH", "Encrypted file path (default: .env.enc)"},
			{"--key-env NAME", "Read current passphrase from env var (last resort)"},
			{"--key-stdin", "Read current passphrase from stdin"},
			{"--new-key-env NAME", "Read new passphrase from env var (last resort)"},
			{"--allow-short-passphrase", "Skip the 15-char minimum for the new passphrase"},
			{"-h, --help", "Show this help page and exit 0"},
		},
		examples: []kvItem{
			{"pogo rekey", "Prompt for current and new passphrase for .env.enc"},
			{"pogo rekey -f .env.prod.enc", "Rekey a specific encrypted file"},
			{"pogo rekey --key-env OLD_PASS --new-key-env NEW_PASS", "Rekey non-interactively via env vars"},
		},
		notes: []string{
			"Generates a fresh random Argon2id salt and AES-256-GCM nonce.",
			"Writes atomically; if anything fails, the original file is untouched.",
			"--new-key-file is disabled on purpose (passphrases are never read from files).",
		},
		exits: standardExits(),
	}
}

func completionHelp() commandDoc {
	return commandDoc{
		name:    "completion",
		summary: "generate shell tab-completion scripts for bash, zsh, or fish",
		usage:   "pogo completion <bash|zsh|fish>",
		args: []kvItem{
			{"shell", "Target shell: bash, zsh, or fish"},
		},
		flags: []kvItem{
			{"-h, --help", "Show this help page and exit 0"},
		},
		examples: []kvItem{
			{"pogo completion bash > ~/.local/share/bash-completion/completions/pogo", "Install Bash completion"},
			{"source <(pogo completion bash)", "Enable Bash completion in current shell"},
			{"pogo completion zsh > \"${fpath[1]}/_pogo\"", "Install Zsh completion"},
			{"pogo completion fish > ~/.config/fish/completions/pogo.fish", "Install Fish completion"},
		},
		notes: []string{
			"Completes all pogo subcommands, per-command flags, framework names, and env file paths.",
			"After `pogo run -- `, completion switches to executable commands and arguments.",
			"Does not read or touch passphrases or encrypted files.",
		},
		exits: []kvItem{
			{"0", "Completion script printed to stdout"},
			{"1", "Unknown shell name or extra arguments"},
		},
	}
}

func skillHelp() commandDoc {
	return commandDoc{
		name:    "skill",
		summary: "print the agent and framework reference guide",
		usage:   "pogo skill [flags]",
		flags: []kvItem{
			{"--list", "Print available framework names, one per line"},
			{"--framework NAME", "Print notes for a single framework"},
			{"-h, --help", "Show this help page and exit 0"},
		},
		examples: []kvItem{
			{"pogo skill", "Print the full guide"},
			{"pogo skill --list", "List available framework IDs"},
			{"pogo skill --framework nextjs", "Print Next.js notes"},
		},
		notes: []string{
			"Does not read passphrases or access the network.",
		},
		exits: []kvItem{
			{"0", "Guide printed to stdout"},
			{"1", "Unknown framework name or conflicting flags"},
		},
	}
}

func helpHelp() commandDoc {
	return commandDoc{
		name:    "help",
		summary: "show help for pogo or a specific command",
		usage:   "pogo help [command]",
		args: []kvItem{
			{"command", "Optional command name (e.g. run, decrypt, completion)"},
		},
		flags: []kvItem{
			{"-h, --help", "Show this help page and exit 0"},
		},
		examples: []kvItem{
			{"pogo help", "Show the main pogo overview"},
			{"pogo help decrypt", "Show help for `pogo decrypt`"},
			{"pogo help docker", "Show the Docker & Compose passphrase guide"},
		},
		notes: []string{
			"`pogo help <cmd>`, `pogo <cmd> --help`, and `pogo <cmd> -h` print identical output.",
		},
		exits: []kvItem{
			{"0", "Help printed to stdout"},
			{"1", "Unknown command name"},
		},
	}
}

func versionHelp() commandDoc {
	return commandDoc{
		name:    "version",
		summary: "print the running pogo version and exit",
		usage:   "pogo version",
		flags: []kvItem{
			{"-h, --help", "Show this help page and exit 0"},
		},
		examples: []kvItem{
			{"pogo version", "Print version (e.g. pogo 1.0.10)"},
			{"pogo --version", "Same as `pogo version`"},
			{"pogo -V", "Short form of `--version`"},
		},
		notes: []string{
			"Does not read passphrases or access the network.",
		},
		exits: []kvItem{
			{"0", "Version printed to stdout"},
		},
	}
}

func upgradeHelp() commandDoc {
	return commandDoc{
		name:    "upgrade",
		summary: "download and install a pogo release from GitHub",
		usage:   "pogo upgrade [flags]",
		flags: []kvItem{
			{"--check", "Check for a newer release without installing (exit 10 if available)"},
			{"--yes", "Install without asking for confirmation"},
			{"--version vX.Y.Z", "Install a specific tagged release instead of latest"},
			{"-h, --help", "Show this help page and exit 0"},
		},
		examples: []kvItem{
			{"pogo upgrade --check", "Check whether a newer release exists"},
			{"pogo upgrade", "Upgrade interactively to the latest release"},
			{"pogo upgrade --yes", "Upgrade non-interactively"},
			{"pogo upgrade --version v1.0.10 --yes", "Install a specific release"},
		},
		notes: []string{
			"Verifies the release binary against SHA256SUMS before replacing the executable.",
			"`upgrade` is the only pogo command that uses the network (no telemetry, no passphrase).",
		},
		exits: []kvItem{
			{"0", "Already up to date, or upgrade completed"},
			{"1", "Download, checksum, permission, or usage error"},
			{"10", "`--check` found a newer (or different pinned) release"},
		},
	}
}

func doctorHelp() commandDoc {
	return commandDoc{
		name:    "doctor",
		summary: "report which passphrase prompt and editor pogo would use here",
		usage:   "pogo doctor",
		flags: []kvItem{
			{"-h, --help", "Show this help page and exit 0"},
		},
		examples: []kvItem{
			{"pogo doctor", "Check passphrase prompt and editor availability"},
			{"POGO_EDITOR=\"code --wait\" pogo doctor", "Check with a custom editor"},
			{"pogo doctor --help", "Show this help page"},
		},
		notes: []string{
			"Checks TTY, POGO_ASKPASS, editor IPC, Lattice Web UI, Herdr/Ovis, macOS dialog, and desktop askpass.",
			"Inside agent TUIs (Codex, AGY, OpenCode, Grok, Claude), Pogo bubbles out-of-band to Lattice Web UI or Ovis/Herdr so the agent never sees the passphrase.",
			"Never reads, prints, or stores a passphrase.",
			"Exits 0 if a passphrase prompt is available, 1 otherwise.",
		},
		exits: []kvItem{
			{"0", "A passphrase prompt is available in this environment"},
			{"1", "No passphrase prompt is available"},
		},
	}
}

func dockerHelp() commandDoc {
	return commandDoc{
		name:    "docker",
		summary: "show the Docker & Compose passphrase guide (does not run Docker)",
		usage:   "pogo docker",
		flags: []kvItem{
			{"-h, --help", "Show this help page and exit 0"},
		},
		examples: []kvItem{
			{"docker run -it --rm -v \"$PWD/.env.enc:/app/.env.enc:ro\" IMAGE", "Interactive TTY prompt"},
			{"op read op://vault/pogo/pass | docker run -i --rm -v \"$PWD/.env.enc:/app/.env.enc:ro\" IMAGE", "Pipe from 1Password"},
			{"docker compose run --rm app", "Interactive Compose run"},
			{"pogo run -- docker run --rm -e API_KEY alpine printenv API_KEY", "Forward env from host"},
		},
		sections: []extraSection{
			{
				title: "Which method should I pick?",
				lines: []string{
					"Interactive person at keyboard   docker run -it / docker compose run",
					"Shell prompt, once at start      read -rs + --key-stdin (then unset)",
					"Password manager (op, pass)      --key-stdin piped from manager stdout",
					"Compose without TTY              docker compose run -T with --key-stdin",
					"Passphrase already in env        --key-env (last resort; visible in docker inspect)",
				},
			},
			{
				title: "Recipes",
				lines: []string{
					"1. Interactive (PID 1, never in docker inspect):",
					"   ENTRYPOINT [\"pogo\", \"run\", \"-f\", \"/app/.env.enc\", \"--\"]",
					"   CMD [\"node\", \"server.js\"]",
					"   docker run -it --rm -v \"$PWD/.env.enc:/app/.env.enc:ro\" IMAGE",
					"   Prompts: Enter passphrase for key '.env.enc': (turns echo off, reads one line)",
					"",
					"2. --key-stdin from shell prompt or password manager:",
					"   ENTRYPOINT [\"pogo\", \"run\", \"-f\", \"/app/.env.enc\", \"--key-stdin\", \"--\"]",
					"   read -rs POGO_PASS && printf '%s' \"$POGO_PASS\" | docker run -i --rm -v \"$PWD/.env.enc:/app/.env.enc:ro\" IMAGE ; unset POGO_PASS",
					"   op read op://vault/pogo/passphrase | docker compose run -T --rm app",
					"",
					"3. --key-env (last resort; docker inspect and /proc show the env var):",
					"   ENTRYPOINT [\"pogo\", \"run\", \"-f\", \"/app/.env.enc\", \"--key-env\", \"POGO_KEY\", \"--\"]",
					"   docker run --rm -e POGO_KEY -v \"$PWD/.env.enc:/app/.env.enc:ro\" IMAGE",
				},
			},
		},
		notes: []string{
			"Mount .env.enc read-only (`:ro`). Never mount or bake a passphrase file into an image.",
			"Pogo uses exec so your CMD runs as PID 1 and receives docker stop cleanly (omit --init).",
			"With --key-stdin on a TTY (`docker run -it`), Pogo turns echo off and reads one line (no Ctrl-D needed).",
			"Run `pogo skill --framework docker` for full Dockerfile and Compose examples.",
		},
		exits: []kvItem{
			{"0", "Guide printed (in containers, docker run exits with your program's exit code)"},
		},
	}
}

func unknownShellError(shell string) error {
	return fmt.Errorf("Unknown shell %q.\nSupported shells: bash, zsh, fish.\nExample: pogo completion bash", shell)
}
