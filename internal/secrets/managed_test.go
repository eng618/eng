package secrets

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eng618/eng/internal/log"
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

func TestPushMixedTemplatesAndRaw(t *testing.T) {
	t.Setenv("BWS_ACCESS_TOKEN", "fake")
	old := bwsInvoke
	defer func() { bwsInvoke = old }()
	writes := 0
	bwsInvoke = func(args ...string) ([]byte, error) {
		if args[1] == "list" {
			return []byte("[]"), nil
		}
		if args[1] != "create" || args[2] != "server/nas/password" {
			t.Fatal("unexpected upload")
		}
		writes++
		return []byte(`{"id":"fake"}`), nil
	}
	root := t.TempDir()
	path := filepath.Join(root, "server.manifest")
	if err := os.WriteFile(
		path,
		[]byte("@template:app.xml|server|app_key\n@raw:password|server/nas|password\n"),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "password"), []byte("fake\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := Managed{
		Root:    root,
		Paths:   []string{path},
		Project: "test",
		Action:  "push",
		Confirm: func(string) bool { return true },
	}
	for _, name := range []string{"", "server/nas/password"} {
		m.Name = name
		if err := m.Run(); err != nil {
			t.Fatal(err)
		}
	}
	m.Name = "server/app_key"
	if err := m.Run(); err == nil || !strings.Contains(err.Error(), "Bitwarden") {
		t.Fatal("expected template edit instructions")
	}
	if writes != 2 {
		t.Fatalf("expected two raw uploads, got %d", writes)
	}
}

func TestReconcileMixedEnvironment(t *testing.T) {
	t.Setenv("BWS_ACCESS_TOKEN", "test")
	old := bwsInvoke
	defer func() { bwsInvoke = old }()
	response := `[{"key":"g/DB","value":"same-secret"},{"key":"g/AUDIO","value":"remote-secret"},{"key":"g/PI","value":"pi-secret"},{"key":"g/RDP","value":"rdp-secret"},{"key":"g/OTHER","value":"other-secret"}]`
	bwsInvoke = func(args ...string) ([]byte, error) {
		if args[1] != "list" {
			t.Fatal("pull attempted upload")
		}
		return []byte(response), nil
	}
	var logs bytes.Buffer
	log.SetWriters(&logs, &logs)
	defer log.ResetWriters()
	root := t.TempDir()
	file := filepath.Join(root, ".env")
	manifest := filepath.Join(root, "server.manifest")
	write := func(p, s string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	read := func() string {
		t.Helper()
		v, e := os.ReadFile(file)
		if e != nil {
			t.Fatal(e)
		}
		return string(v)
	}
	const original = "# keep\r\nDB=same-secret\r\nAUDIO=local-secret\r\nRDP=\r\nOTHER_SETTING=untouched\r\n"
	write(file, original)
	write(manifest, ".env|g|DB,AUDIO,PI,RDP,ABSENT\n@raw:other|g|OTHER\n")
	m := Managed{Root: root, Paths: []string{manifest}, Project: "test", Action: "doctor"}
	if m.Run() == nil {
		t.Fatal("expected conflicts")
	}
	for _, want := range []string{"g/AUDIO", "g/PI", "g/RDP", "g/ABSENT", "missing in Bitwarden", "local value is empty"} {
		if !strings.Contains(logs.String(), want) {
			t.Fatalf("missing diagnostic %s", want)
		}
	}
	if strings.Contains(logs.String(), "g/DB") {
		t.Fatal("nonverbose match")
	}
	m.Verbose = true
	m.Action = "pull"
	m.Dry = true
	prompted := 0
	m.Resolve = func(rel, name string) (bool, error) { prompted++; return name == "g/RDP", nil }
	if m.Run() == nil || prompted != 0 || read() != original {
		t.Fatal("dry run mutated or prompted")
	}
	if !strings.Contains(logs.String(), "g/DB") {
		t.Fatal("missing verbose match")
	}
	if _, err := os.Stat(filepath.Join(root, ".local")); !os.IsNotExist(err) {
		t.Fatal("preview wrote metadata")
	}
	m.Dry = false
	if m.Run() == nil || prompted != 2 {
		t.Fatal("expected unresolved issues")
	}
	expected := strings.Replace(original, "RDP=", "RDP=rdp-secret", 1) + "PI=pi-secret\r\n"
	if read() != expected {
		t.Fatal("unexpected partial merge")
	}
	if _, err := os.Stat(filepath.Join(root, "other")); err != nil {
		t.Fatal(err)
	}
	m.Resolve = nil
	response = strings.Replace(response, "pi-secret", "pi-new-secret", 1)
	write(file, expected+"EXTRA=keep\r\n")
	if m.Run() == nil || read() != strings.Replace(expected, "pi-secret", "pi-new-secret", 1)+"EXTRA=keep\r\n" {
		t.Fatal("unrelated edit blocked remote update or conflict was lost")
	}
	if strings.Contains(logs.String(), "-secret") {
		t.Fatal("secret leaked in logs")
	}
}

func TestLegacyFingerprintAndDuplicateAssignments(t *testing.T) {
	t.Setenv("BWS_ACCESS_TOKEN", "test")
	root := t.TempDir()
	file := filepath.Join(root, ".env")
	original := []byte("A=old\nB=1\nB=2\n")
	m := Managed{Root: root, Action: "pull"}
	state, _, err := m.state(".env")
	if err != nil {
		t.Fatal(err)
	}
	if err = atomicWrite(state, fingerprint(original)); err != nil {
		t.Fatal(err)
	}
	if err = atomicWrite(file, original); err != nil {
		t.Fatal(err)
	}
	entry := DotfilesSecretsEntry{RelativeFile: ".env", Prefix: "demo", Keys: []string{"A", "B"}}
	remote := map[string]bwsSecret{"demo/A": {Value: "new"}, "demo/B": {Value: "ambiguous"}}
	if err = m.planEnv(entry, remote, file, original, false); err != nil {
		t.Fatal(err)
	}
	if m.issues != 1 || len(m.changes) != 1 {
		t.Fatal("expected one duplicate and one safe legacy update")
	}
	if err = m.changes[0](); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(file)
	if err != nil || string(got) != "A=new\nB=1\nB=2\n" {
		t.Fatal("unsafe migration")
	}
}
