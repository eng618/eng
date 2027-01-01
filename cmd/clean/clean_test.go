package clean

import (
	"bytes"
	"testing"
)

func TestCleanPromptHasNoDefaultTimeout(t *testing.T) {
	if got := CleanCmd.Flags().Lookup("cleanup-timeout").DefValue; got != "0" {
		t.Fatalf("expected no default timeout, got %s seconds", got)
	}
}

func TestCleanCommandHelp(t *testing.T) {
	buf := new(bytes.Buffer)
	CleanCmd.SetOut(buf)
	CleanCmd.SetArgs([]string{"--help"})

	err := CleanCmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error executing clean --help: %v", err)
	}

	output := buf.String()
	expectedFlags := []string{
		"--scan",
		"--only",
		"--dev-caches",
		"--docker",
		"--all-images",
		"--older-than",
		"--journal",
		"--journal-size",
		"--packages",
		"--asdf",
		"--brew",
		"--dry-run",
		"--yes",
	}
	for _, flag := range expectedFlags {
		if !bytes.Contains([]byte(output), []byte(flag)) {
			t.Errorf("expected flag %q in clean help output", flag)
		}
	}
}
