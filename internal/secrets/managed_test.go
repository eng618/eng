package secrets

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestManagedLifecycle(t *testing.T) {
	t.Setenv("BWS_ACCESS_TOKEN", "fake")
	old := bwsInvoke
	defer func() { bwsInvoke = old }()
	response := "[]"
	bwsInvoke = func(args ...string) ([]byte, error) { return []byte(response), nil }
	root := t.TempDir()
	path := filepath.Join(root, "shared.manifest")
	target := filepath.Join(root, "key")
	if err := os.WriteFile(path, []byte("@raw:key|demo|token\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := Managed{Root: root, Paths: []string{path}, Project: "test", Action: "pull"}
	if m.Run() == nil {
		t.Fatal("missing secret accepted")
	}
	response = `[{"key":"demo/token","value":"one"}]`
	m.Dry = true
	if err := m.Run(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatal("dry run wrote output")
	}
	m.Dry = false
	for _, v := range []string{"one", "one", "two"} {
		response = `[{"key":"demo/token","value":"` + v + `"}]`
		if err := m.Run(); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(target)
		if err != nil || string(data) != v+"\n" {
			t.Fatal("restore mismatch")
		}
	}
	if err := os.WriteFile(target, []byte("local"), 0o600); err != nil {
		t.Fatal(err)
	}
	if m.Run() == nil {
		t.Fatal("overwrote local changes")
	}
	if err := os.Symlink(target, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"link", "../escape", "/tmp/escape"} {
		if _, err := safeTarget(root, p); err == nil {
			t.Fatal("unsafe path")
		}
	}
	bwsInvoke = func(args ...string) ([]byte, error) { return []byte("private"), errors.New("private") }
	if _, err := invokeBWSWithRetry("private"); err == nil || strings.Contains(err.Error(), "private") {
		t.Fatal("unredacted failure")
	}
}

func TestStaticEscaping(t *testing.T) {
	for ext, source := range map[string]string{"json": `{"key": {{ secret "demo/key" }}}`, "yaml": `key: {{ secret "demo/key" }}`, "xml": `<key>{{ secret "demo/key" }}</key>`} {
		path := filepath.Join(t.TempDir(), "file."+ext+".tmpl")
		if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := renderStatic(path, "demo", map[string]string{"key": "<&\"\nline"}); err != nil {
			t.Fatal(err)
		}
	}
}
