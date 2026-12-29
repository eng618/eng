package secrets

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func atomicWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".eng-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func safeTarget(root, rel string) (string, error) {
	if !filepath.IsLocal(rel) || filepath.Clean(rel) != rel || rel == "." {
		return "", errors.New("unsafe manifest path")
	}
	p := root
	for _, part := range strings.Split(rel, "/") {
		p = filepath.Join(p, part)
		info, err := os.Lstat(p)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("symlink in %s", rel)
		}
	}
	return p, nil
}

type Managed struct {
	seen                        map[string]bool
	changes                     []func() error
	matched                     bool
	Root, Project, Action, Name string
	Paths                       []string
	Dry, Force                  bool
	Confirm                     func(string) bool
}

func fingerprint(data []byte) []byte {
	h := hmac.New(sha256.New, []byte(os.Getenv("BWS_ACCESS_TOKEN")))
	h.Write(data)
	return h.Sum(nil)
}

func (m Managed) Run() error {
	m.seen = map[string]bool{}
	for _, path := range m.Paths {
		manifest, err := LoadDotfilesSecretsManifest(path)
		if err != nil {
			return err
		}
		project, err := resolveDotfilesSecretsProjectID(m.Project, manifest.ProjectID)
		if err != nil {
			return err
		}
		var remote map[string]bwsSecret
		if m.Action != "list" && len(manifest.Entries) > 0 {
			if err = ensureBWSTokenConfigured(); err != nil {
				return err
			}
			remote, err = listBWSSecretsByKey(project)
			if err != nil {
				return err
			}
		}
		for _, entry := range manifest.Entries {
			if err = m.prepare(entry, remote, project); err != nil {
				return err
			}
		}
	}
	if m.Action == "push" && m.Name != "" && !m.matched {
		return errors.New("unknown secret")
	}
	if m.Dry || len(m.changes) == 0 {
		return nil
	}
	if m.Action == "push" && (m.Confirm == nil || !m.Confirm("Upload listed secrets?")) {
		return errors.New("upload canceled")
	}
	for _, apply := range m.changes {
		if err := apply(); err != nil {
			return err
		}
	}
	return nil
}

func (m *Managed) prepare(entry DotfilesSecretsEntry, remote map[string]bwsSecret, project string) error {
	rel, raw := strings.CutPrefix(entry.RelativeFile, "@raw:")
	rel, static := strings.CutPrefix(rel, "@template:")
	if static && m.Action == "push" {
		if m.Name == "" {
			fmt.Println("Skipping pull-only template", rel)
			return nil
		}
		for _, key := range entry.Keys {
			if m.Name == entry.Prefix+"/"+key {
				return fmt.Errorf("edit template secrets in Bitwarden for %s", rel)
			}
		}
		return nil
	}
	if raw && len(entry.Keys) != 1 {
		return fmt.Errorf("raw file requires one key")
	}
	target, err := safeTarget(m.Root, rel)
	if err != nil {
		return err
	}
	if m.seen[target] {
		return fmt.Errorf("duplicate destination %s", rel)
	}
	m.seen[target] = true
	if m.Action == "list" {
		for _, k := range entry.Keys {
			fmt.Printf("%s/%s -> %s\n", entry.Prefix, k, rel)
		}
		return nil
	}
	local, err := os.ReadFile(target)
	missing := errors.Is(err, os.ErrNotExist)
	if err != nil && !missing {
		return err
	}

	return m.planValues(entry, remote, project, rel, target, raw, static, missing, local)
}

func (m *Managed) planValues(
	entry DotfilesSecretsEntry,
	remote map[string]bwsSecret,
	project, rel, target string,
	raw, static, missing bool,
	local []byte,
) error {
	var err error
	values := map[string]string{}
	if !missing && !raw && !static {
		values, err = readEnvValues(target)
		if err != nil {
			return err
		}
	}
	if raw {
		values[entry.Keys[0]] = strings.TrimSuffix(string(local), "\n")
	}
	replacements := map[string]string{}
	for _, key := range entry.Keys {
		name := entry.Prefix + "/" + key
		s, exists := remote[name]
		if m.Action == "push" {
			if m.Name != "" && name != m.Name {
				continue
			}
			m.matched = true
			v := values[key]
			if strings.TrimSpace(v) == "" {
				return fmt.Errorf("missing local %s", name)
			}
			if exists && s.Value == v {
				continue
			}
			if strings.ContainsAny(v, "\r\n\x00") {
				return fmt.Errorf("invalid value for %s", name)
			}
			fmt.Println("Upload", name, "from", rel, "to project", project)
			m.changes = append(m.changes, func() error {
				if exists {
					return editBWSSecret(s.ID, project, v)
				}
				_, e := createBWSSecret(name, v, project)
				return e
			})
			continue
		}
		if !exists || s.Value == "" {
			return fmt.Errorf("missing secret %s", name)
		}
		if !static && strings.ContainsAny(s.Value, "\r\n\x00") {
			return fmt.Errorf("invalid single-line value for %s", name)
		}
		replacements[key] = s.Value
	}
	if m.Action == "push" {
		return nil
	}
	var data []byte
	if static {
		tmpl, e := safeTarget(m.Root, rel+".tmpl")
		if e != nil {
			return e
		}
		data, e = renderStatic(tmpl, entry.Prefix, replacements)
		if e != nil {
			return fmt.Errorf("%s: %w", rel, e)
		}
	} else if raw {
		data = []byte(replacements[entry.Keys[0]] + "\n")
	} else {
		base := target
		if missing {
			base, err = safeTarget(m.Root, rel+".example")
			if err != nil {
				return err
			}
		}
		rendered, e := renderEnvTemplate(base, replacements)
		if e != nil {
			return e
		}
		data = []byte(rendered)
	}

	return m.planWrite(rel, target, missing, data, local)
}

func (m *Managed) planWrite(rel, target string, missing bool, data, local []byte) error {
	state, err := safeTarget(m.Root, fmt.Sprintf(".local/state/eng/dotfiles/%x", sha256.Sum256([]byte(rel))))
	if err != nil {
		return err
	}
	prior, _ := os.ReadFile(state)
	same := bytes.Equal(local, data)
	if !missing && !same && !m.Force && !hmac.Equal(prior, fingerprint(local)) {
		return fmt.Errorf("local changes in %s; review then push or pull --force", rel)
	}
	if same {
		fmt.Println("Current", rel)
	} else {
		fmt.Println("Update", rel)
	}
	if m.Action == "pull" {
		m.changes = append(m.changes, func() error {
			now, e := os.ReadFile(target)
			if (missing && !errors.Is(e, os.ErrNotExist)) || (!missing && (e != nil || !bytes.Equal(now, local))) {
				return fmt.Errorf("changed during sync: %s", rel)
			}
			if !same {
				if e = atomicWrite(target, data); e != nil {
					return e
				}
			} else if e = os.Chmod(target, 0o600); e != nil {
				return e
			}
			return atomicWrite(state, fingerprint(data))
		})
	}
	return nil
}
