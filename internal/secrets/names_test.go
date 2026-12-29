package secrets

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNameResolution(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "server.manifest")
	mapping := filepath.Join(root, "names.map")
	write := func(path, value string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(value), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, bad := range []string{"foo|server/UPPER/token", "x|server/app/a\ny|server/app/a", "x|server/app/a\nserver/app/a|server/app/b"} {
		write(mapping, bad)
		if _, err := LoadNames(file); err == nil {
			t.Fatal("invalid mapping accepted")
		}
	}
	write(mapping, "legacy/KEY|server/demo/token\n")
	write(file, "@raw:token|legacy|KEY\n")
	t.Setenv("BWS_ACCESS_TOKEN", "test")
	old := bwsInvoke
	defer func() { bwsInvoke = old }()
	response := `[{"key":"server/demo/token","value":"new","id":"123"}]`
	edited := false
	bwsInvoke = func(args ...string) ([]byte, error) {
		if args[1] == "list" {
			return []byte(response), nil
		}
		if args[1] != "edit" || args[2] != "123" {
			t.Fatal("expected existing ID")
		}
		edited = true
		return nil, nil
	}
	m := Managed{Root: root, Project: "test", Paths: []string{file}, Action: "pull"}
	if err := m.Run(); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(root, "token"), "changed\n")
	m.Action = "push"
	m.Name = "server/demo/token"
	m.Confirm = func(string) bool { return true }
	if err := m.Run(); err != nil || !edited {
		t.Fatalf("renamed push failed: %v", err)
	}
	response = `[{"key":"legacy/KEY","value":"a"},{"key":"server/demo/token","value":"b"}]`
	if m.Run() == nil {
		t.Fatal("name collision accepted")
	}
}

func TestRawMappingLifecycle(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "bin", "secrets")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "shared.manifest")
	if err := os.WriteFile(path, []byte("# header\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	edit := func(action, name string, dry bool) error {
		return EditRawMapping(
			root,
			"main",
			action,
			name,
			dry,
			func(string) error { return nil },
			func(string, bool) (bool, error) { return true, nil },
		)
	}
	name := "shared/app/token"
	for _, bad := range []string{"work/app/token", "shared/../token", "shared/app/TOKEN"} {
		if edit("add", bad, false) == nil {
			t.Fatal("invalid name accepted")
		}
	}
	if err := edit("add", name, true); err != nil {
		t.Fatal(err)
	}
	if err := edit("add", name, false); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "@raw:.config/eng/dotfiles/shared/app/token|shared/app|token") {
		t.Fatal("missing new mapping")
	}
	if edit("add", name, false) == nil {
		t.Fatal("duplicate accepted")
	}
	if err := edit("remove", name, false); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(path)
	if err != nil || string(data) != "# header\n" {
		t.Fatal("unrelated content changed")
	}
}
