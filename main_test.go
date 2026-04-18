package main

import (
	"bytes"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

func TestCLIIntegrationSuccess(t *testing.T) {
	result := runCLIProcess(t, "", "10\n20\n30\n40\n")

	if result.exitCode != 0 {
		t.Fatalf("exitCode = %d, want 0, stderr = %q", result.exitCode, result.stderr)
	}

	wantStdout := "" +
		"9 11\n" +
		"18 30\n" +
		"24 40\n" +
		"31 49\n"
	if result.stdout != wantStdout {
		t.Fatalf("stdout = %q, want %q", result.stdout, wantStdout)
	}

	if result.stderr != "" {
		t.Fatalf("stderr = %q, want empty", result.stderr)
	}

	lines := strings.Split(strings.TrimSpace(result.stdout), "\n")
	if len(lines) != 4 {
		t.Fatalf("line count = %d, want 4", len(lines))
	}

	linePattern := regexp.MustCompile(`^-?\d+ -?\d+$`)
	for _, line := range lines {
		if !linePattern.MatchString(line) {
			t.Fatalf("output line %q does not match strict <lower> <upper> format", line)
		}
	}
}

func TestCLIIntegrationInvalidInput(t *testing.T) {
	result := runCLIProcess(t, "", "10\nabc\n30\n")

	if result.exitCode == 0 {
		t.Fatalf("exitCode = %d, want non-zero", result.exitCode)
	}

	wantStdout := "9 11\n"
	if result.stdout != wantStdout {
		t.Fatalf("stdout = %q, want %q", result.stdout, wantStdout)
	}

	wantStderr := "error: invalid numeric input at line 2: \"abc\"\n"
	if result.stderr != wantStderr {
		t.Fatalf("stderr = %q, want %q", result.stderr, wantStderr)
	}
}

func TestCLIIntegrationRejectsArguments(t *testing.T) {
	result := runCLIProcess(t, "unexpected.txt", "")

	if result.exitCode == 0 {
		t.Fatalf("exitCode = %d, want non-zero", result.exitCode)
	}

	if result.stdout != "" {
		t.Fatalf("stdout = %q, want empty", result.stdout)
	}

	wantStderr := "error: expected no arguments: input is read from stdin\n"
	if result.stderr != wantStderr {
		t.Fatalf("stderr = %q, want %q", result.stderr, wantStderr)
	}
}

func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}

	args := os.Args
	for i, arg := range args {
		if arg == "--" {
			os.Args = append([]string{args[0]}, args[i+1:]...)
			main()
			return
		}
	}

	t.Fatal("helper process missing -- separator")
}

type cliResult struct {
	stdout   string
	stderr   string
	exitCode int
}

func runCLIProcess(t *testing.T, arg string, stdin string) cliResult {
	t.Helper()

	cmdArgs := []string{"-test.run=TestHelperProcess", "--"}
	if arg != "" {
		cmdArgs = append(cmdArgs, arg)
	}

	cmd := exec.Command(os.Args[0], cmdArgs...)
	cmd.Env = append(os.Environ(), "GO_WANT_HELPER_PROCESS=1")
	cmd.Stdin = strings.NewReader(stdin)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	result := cliResult{
		stdout: stdout.String(),
		stderr: stderr.String(),
	}

	if err == nil {
		return result
	}

	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("command error = %v", err)
	}

	result.exitCode = exitErr.ExitCode()
	return result
}
