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

	"github.com/eng618/eng/internal/log"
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
	names                       map[string]string
	Verbose                     bool
	Resolve                     func(rel, name string) (bool, error)
	issues, current, updates    int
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
		m.names, err = LoadNames(path)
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
		if err = m.resolveNames(remote); err != nil {
			return err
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
	if m.Dry || len(m.changes) == 0 || (m.Action == "push" && m.issues > 0) {
		return m.report()
	}
	if m.Action == "push" && (m.Confirm == nil || !m.Confirm("Upload listed secrets?")) {
		return errors.New("upload canceled")
	}
	for _, apply := range m.changes {
		if err := apply(); err != nil {
			return err
		}
	}
	return m.report()
}

func (m *Managed) prepare(entry DotfilesSecretsEntry, remote map[string]bwsSecret, project string) error {
	rel, raw := strings.CutPrefix(entry.RelativeFile, "@raw:")
	rel, static := strings.CutPrefix(rel, "@template:")
	if static && m.Action == "push" {
		if m.Name == "" {
			log.Verbose(m.Verbose, "Skipping pull-only template %s", rel)
			return nil
		}
		for _, key := range entry.Keys {
			if m.Name == entry.Prefix+"/"+key || m.Name == m.canonical(entry.Prefix+"/"+key) {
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
			log.Message("%s -> %s", m.canonical(entry.Prefix+"/"+k), rel)
		}
		return nil
	}
	local, err := os.ReadFile(target)
	missing := errors.Is(err, os.ErrNotExist)
	if err != nil && !missing {
		return err
	}

	if !raw && !static && m.Action != "push" {
		return m.planEnv(entry, remote, target, local, missing)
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
	if m.Action == "push" {
		return m.planPush(entry, remote, project, rel, raw, missing, local)
	}
	before := m.issues
	replacements := map[string]string{}
	for _, key := range entry.Keys {
		name := entry.Prefix + "/" + key
		s, exists := remote[name]
		if !exists || s.Value == "" {
			m.issue(rel, name, "missing in Bitwarden")
			continue
		}
		if !static && strings.ContainsAny(s.Value, "\r\n\x00") {
			m.issue(rel, name, "invalid single-line value")
			continue
		}
		replacements[key] = s.Value
	}
	if before != m.issues {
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
	} else {
		data = []byte(replacements[entry.Keys[0]] + "\n")
	}
	state, prior, err := m.state(rel)
	if err != nil {
		return err
	}
	name := entry.Prefix + "/" + entry.Keys[0]
	if static {
		name = "rendered template"
	}
	if !missing && !bytes.Equal(local, data) && !hmac.Equal(prior, fingerprint(local)) {
		ok, e := m.accept(rel, name)
		if e != nil {
			return e
		}
		if !ok {
			m.issue(rel, name, "local file differs")
			return nil
		}
	}
	m.queueWrite(rel, target, missing, local, data, state, fingerprint(data), false)
	return nil
}

func (m *Managed) queueWrite(
	rel, target string,
	missing bool,
	local, data []byte,
	state string,
	metadata []byte,
	unresolved bool,
) {
	same := !missing && bytes.Equal(local, data)
	if same && !unresolved {
		m.current++
		log.Verbose(m.Verbose, "Current %s", rel)
	} else if !same {
		m.updates++
		if missing {
			log.Verbose(m.Verbose || m.Dry, "Create %s", rel)
		} else {
			log.Verbose(m.Verbose || m.Dry, "Update %s", rel)
		}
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
			return atomicWrite(state, metadata)
		})
	}
}

func (m *Managed) planPush(
	entry DotfilesSecretsEntry,
	remote map[string]bwsSecret,
	project, rel string,
	raw, missing bool,
	local []byte,
) error {
	p := newEnvPlan(rel, local, local, nil, missing)
	for _, key := range entry.Keys {
		name := entry.Prefix + "/" + key
		s, exists := remote[name]

		if m.Name != "" && name != m.Name && m.canonical(name) != m.Name {
			continue
		}
		m.matched = true
		v, found, duplicate := p.value(key)
		if raw {
			v, found, duplicate = strings.TrimSuffix(string(local), "\n"), !missing, false
		}
		if duplicate {
			m.issue(rel, name, "duplicate local assignments")
			continue
		}
		if strings.TrimSpace(v) == "" {
			if found {
				m.issue(rel, name, "local value is empty")
			} else {
				m.issue(rel, name, "missing locally")
			}
			continue
		}
		if exists && s.Value == v {
			m.detail(rel, name, "matches")
			continue
		}
		if strings.ContainsAny(v, "\r\n\x00") {
			return fmt.Errorf("invalid value for %s", name)
		}
		log.Message("Upload %s from %s to project %s", m.canonical(name), rel, project)
		m.changes = append(m.changes, func() error {
			if exists {
				return editBWSSecret(s.ID, project, v)
			}
			_, e := createBWSSecret(m.canonical(name), v, project)
			return e
		})
	}
	return nil
}
