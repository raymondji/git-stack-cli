package libgit

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPushInteractivePassesTerminalInput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake git executable uses a shell script")
	}

	dir := t.TempDir()
	argsPath := filepath.Join(dir, "args")
	stdinPath := filepath.Join(dir, "stdin")
	fakeGit := filepath.Join(dir, "git")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$GIT_TEST_ARGS\"\ncat > \"$GIT_TEST_STDIN\"\n"
	if err := os.WriteFile(fakeGit, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GIT_TEST_ARGS", argsPath)
	t.Setenv("GIT_TEST_STDIN", stdinPath)

	stdinReader, stdinWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer stdinReader.Close()
	if _, err := stdinWriter.WriteString("credential-response\n"); err != nil {
		t.Fatal(err)
	}
	if err := stdinWriter.Close(); err != nil {
		t.Fatal(err)
	}
	originalStdin := os.Stdin
	os.Stdin = stdinReader
	defer func() { os.Stdin = originalStdin }()

	if _, err := New().Push("topic", PushOpts{Force: true, Interactive: true}); err != nil {
		t.Fatalf("Push() error = %v", err)
	}

	args, err := os.ReadFile(argsPath)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Fields(string(args)), []string{"push", "origin", "topic", "--force"}; !equalStrings(got, want) {
		t.Fatalf("git args = %v, want %v", got, want)
	}

	stdin, err := os.ReadFile(stdinPath)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(stdin), "credential-response\n"; got != want {
		t.Fatalf("git stdin = %q, want %q", got, want)
	}
}

func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
