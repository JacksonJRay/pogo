package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"pogo/internal/skill"
)

func TestBareCommandsShowHelpWithoutError(t *testing.T) {
	dir := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	for _, cmd := range []string{"run", "encrypt", "convert", "decrypt", "edit", "keys", "rekey", "completion", "docker"} {
		code, stdout, stderr := runCLI(t, cmd)
		if code != 0 {
			t.Errorf("bare `pogo %s` exited %d, want 0 (stderr=%q)", cmd, code, stderr)
		}
		if stderr != "" {
			t.Errorf("bare `pogo %s` wrote to stderr: %q", cmd, stderr)
		}
		want := mustHelp(cmd)
		if stdout != want {
			t.Errorf("bare `pogo %s` output did not match help text", cmd)
		}
	}

	// Explicit missing file still returns exit 1 with an error.
	code, _, stderr := runCLI(t, "decrypt", "-f", filepath.Join(dir, "missing.enc"))
	if code != 1 || !strings.Contains(stderr, "No encrypted file") {
		t.Fatalf("explicit missing file got code=%d stderr=%q", code, stderr)
	}
}

func TestDecryptCustomNamedEncryptedFileWithDashF(t *testing.T) {
	if testing.Short() {
		t.Skip("full Argon2id")
	}
	dir := t.TempDir()
	plain := filepath.Join(dir, ".env.aws-prod-src")
	enc := filepath.Join(dir, ".env.aws-jacksonjray-prod")
	out := filepath.Join(dir, ".env.aws-jacksonjray-prod-decrypted")

	content := "AWS_ACCESS_KEY_ID=AKIAEXAMPLE\nAWS_REGION=us-east-1\n"
	if err := os.WriteFile(plain, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("POGO_TEST_PASS", "pogo-test-passphrase-12345")

	code, _, stderr := runCLI(t, "encrypt", plain, "-o", enc, "--key-env", "POGO_TEST_PASS")
	if code != 0 {
		t.Fatalf("encrypt failed %d: %s", code, stderr)
	}

	// Decrypt non-.enc encrypted file using `pogo decrypt <enc> -f <out>`.
	code, _, stderr = runCLI(t, "decrypt", enc, "-f", out, "--key-env", "POGO_TEST_PASS")
	if code != 0 {
		t.Fatalf("decrypt <non-.enc> -f <out> failed %d: %s", code, stderr)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != content {
		t.Fatalf("decrypted content mismatch: got %q want %q", string(got), content)
	}

	// Without --force, refuses to overwrite existing decrypted file.
	code, _, stderr = runCLI(t, "decrypt", enc, "-f", out, "--key-env", "POGO_TEST_PASS")
	if code != 1 || !strings.Contains(stderr, "--force") {
		t.Fatalf("expected overwrite refusal, got code=%d stderr=%q", code, stderr)
	}

	// With --force, overwrites cleanly even when both files exist on disk.
	code, _, stderr = runCLI(t, "decrypt", enc, "-f", out, "--force", "--key-env", "POGO_TEST_PASS")
	if code != 0 {
		t.Fatalf("decrypt --force failed %d: %s", code, stderr)
	}

	// Also verify `-o` works identically.
	out2 := filepath.Join(dir, ".env.aws-out2")
	code, _, stderr = runCLI(t, "decrypt", enc, "-o", out2, "--key-env", "POGO_TEST_PASS")
	if code != 0 {
		t.Fatalf("decrypt -o failed %d: %s", code, stderr)
	}
	got2, err := os.ReadFile(out2)
	if err != nil {
		t.Fatal(err)
	}
	if string(got2) != content {
		t.Fatalf("decrypt -o content mismatch: got %q", string(got2))
	}
}

func TestCompletionScripts(t *testing.T) {
	code, stdout, stderr := runCLI(t, "completion", "bash")
	if code != 0 || stderr != "" {
		t.Fatalf("completion bash code=%d stderr=%q", code, stderr)
	}
	for _, cmd := range commandNames {
		if !strings.Contains(stdout, cmd) {
			t.Errorf("bash completion missing command %q", cmd)
		}
	}
	for _, fw := range skill.IDs() {
		if !strings.Contains(stdout, fw) {
			t.Errorf("bash completion missing framework %q", fw)
		}
	}
	if bashPath, err := exec.LookPath("bash"); err == nil {
		check := exec.Command(bashPath, "-n")
		check.Stdin = strings.NewReader(stdout)
		if out, err := check.CombinedOutput(); err != nil {
			t.Fatalf("bash -n rejected generated completion script: %v\n%s", err, string(out))
		}
	}

	code, zshOut, stderr := runCLI(t, "completion", "zsh")
	if code != 0 || stderr != "" || !strings.HasPrefix(zshOut, "#compdef pogo\n") {
		t.Fatalf("completion zsh code=%d stderr=%q", code, stderr)
	}
	for _, cmd := range commandNames {
		if !strings.Contains(zshOut, "'"+cmd+":") {
			t.Errorf("zsh completion missing command %q", cmd)
		}
	}

	code, fishOut, stderr := runCLI(t, "completion", "fish")
	if code != 0 || stderr != "" || !strings.Contains(fishOut, "complete -c pogo") {
		t.Fatalf("completion fish code=%d stderr=%q", code, stderr)
	}
	for _, cmd := range commandNames {
		if !strings.Contains(fishOut, "-a '"+cmd+"'") {
			t.Errorf("fish completion missing command %q", cmd)
		}
	}

	code, _, stderr = runCLI(t, "completion", "tcsh")
	if code != 1 || !strings.Contains(stderr, "Supported shells") {
		t.Fatalf("unknown shell code=%d stderr=%q", code, stderr)
	}
}
