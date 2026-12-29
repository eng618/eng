package secrets

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/eng618/eng/internal/log"
)

func (m *Managed) issue(rel, name, reason string) {
	m.issues++
	log.Warn("%s | %s | %s", rel, m.canonical(name), reason)
}

func (m *Managed) detail(rel, name, reason string) {
	log.Verbose(m.Verbose, "%s | %s | %s", rel, m.canonical(name), reason)
}

func (m *Managed) report() error {
	if m.Action == "list" {
		return nil
	}
	if m.Action == "push" {
		if len(m.changes) == 0 && m.issues == 0 {
			log.Message("No uploads needed")
		}
	} else {
		action := "pending"
		if m.Action == "pull" && !m.Dry {
			action = "updated"
		}
		log.Message("Secret files: %d current, %d %s. Unresolved issues: %d", m.current, m.updates, action, m.issues)
	}
	if m.issues > 0 && m.Action == "push" {
		return errors.New("upload blocked by local issues; no secrets uploaded")
	}
	if m.issues > 0 {
		return errors.New(
			"unresolved secrets above; review local values with eng cfg secrets doctor -v or run eng cfg secrets pull --interactive",
		)
	}
	return nil
}

func (m *Managed) accept(rel, name string) (bool, error) {
	if m.Force {
		return true, nil
	}
	if m.Resolve != nil && m.Action == "pull" && !m.Dry {
		return m.Resolve(rel, m.canonical(name))
	}
	return false, nil
}

func (m *Managed) state(rel string) (string, []byte, error) {
	path, err := safeTarget(m.Root, fmt.Sprintf(".local/state/eng/dotfiles/%x", sha256.Sum256([]byte(rel))))
	if err != nil {
		return "", nil, err
	}
	prior, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	return path, prior, err
}

// envPlan retains the original lines and records only values accepted from Bitwarden.
type envPlan struct {
	rel              string
	lines            []string
	positions        map[string][]int
	previous, next   map[string][]byte
	trusted, missing bool
	newline          string
}

func newEnvPlan(rel string, local, base, prior []byte, missing bool) *envPlan {
	p := &envPlan{rel: rel, missing: missing, positions: map[string][]int{}, next: map[string][]byte{}, newline: "\n"}
	if bytes.Contains(base, []byte("\r\n")) {
		p.newline = "\r\n"
	}
	p.lines = strings.SplitAfter(string(base), "\n")
	for i, line := range p.lines {
		k, _, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(k), "export "))
		p.positions[key] = append(p.positions[key], i)
	}
	// A legacy whole-file fingerprint is trustworthy only if that file is unchanged.
	p.trusted = !missing && hmac.Equal(prior, fingerprint(local))
	if !missing && json.Unmarshal(prior, &p.previous) != nil {
		p.previous = nil
	}
	return p
}

func (p *envPlan) replace(key, value string) {
	idx := p.positions[key]
	if len(idx) == 0 {
		end := len(p.lines) - 1
		if p.lines[end] != "" {
			p.lines[end] += p.newline
		}
		p.lines = append(p.lines, key+"="+value+p.newline)
		return
	}
	i := idx[0]
	left, _, _ := strings.Cut(p.lines[i], "=")
	ending := p.lines[i][len(strings.TrimRight(p.lines[i], "\r\n")):]
	p.lines[i] = left + "=" + value + ending
}

func (p *envPlan) value(key string) (value string, found, duplicate bool) {
	idx := p.positions[key]
	if len(idx) > 1 {
		return "", false, true
	}
	if p.missing || len(idx) == 0 {
		return "", false, false
	}
	_, v, _ := strings.Cut(strings.TrimRight(p.lines[idx[0]], "\r\n"), "=")
	return v, true, false
}

func (m *Managed) reconcileKey(p *envPlan, key, name, value string) error {
	current, found, duplicate := p.value(key)
	if duplicate {
		m.issue(p.rel, name, "duplicate local assignments")
		return nil
	}
	stamp := func(v string) []byte { return fingerprint([]byte(p.rel + "\x00" + name + "\x00" + v)) }
	switch {
	case current == value:
		m.detail(p.rel, name, "matches")
	case !found:
		if p.missing {
			m.detail(p.rel, name, "missing locally")
		} else {
			log.Message("Missing locally: %s (%s)", m.canonical(name), p.rel)
		}
		p.replace(key, value)
	case p.trusted || hmac.Equal(p.previous[name], stamp(current)):
		log.Message("Bitwarden update: %s (%s)", m.canonical(name), p.rel)
		p.replace(key, value)
	default:
		useRemote, err := m.accept(p.rel, name)
		if err != nil {
			return err
		}
		if !useRemote {
			reason := "local value differs"
			if current == "" {
				reason = "local value is empty"
			}
			m.issue(p.rel, name, reason)
			return nil
		}
		log.Message("Use Bitwarden: %s (%s)", m.canonical(name), p.rel)
		p.replace(key, value)
	}
	p.next[name] = stamp(value)
	return nil
}

func (m *Managed) planEnv(
	entry DotfilesSecretsEntry,
	remote map[string]bwsSecret,
	target string,
	local []byte,
	missing bool,
) error {
	rel := entry.RelativeFile
	state, prior, err := m.state(rel)
	if err != nil {
		return err
	}
	base := local
	if missing {
		path, e := safeTarget(m.Root, rel+".example")
		if e != nil {
			return e
		}
		base, err = os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read template for %s: %w", rel, err)
		}
	}
	p := newEnvPlan(rel, local, base, prior, missing)
	before := m.issues
	for _, key := range entry.Keys {
		name := entry.Prefix + "/" + key
		value := remote[name].Value
		if value == "" {
			m.issue(rel, name, "missing in Bitwarden")
			continue
		}
		if strings.ContainsAny(value, "\r\n\x00") {
			m.issue(rel, name, "invalid single-line value")
			continue
		}
		if err = m.reconcileKey(p, key, name, value); err != nil {
			return err
		}
	}
	data := []byte(strings.Join(p.lines, ""))
	// Never create an incomplete configuration from example defaults.
	if before != m.issues && (missing || len(p.next) == 0) {
		return nil
	}
	metadata, err := json.Marshal(p.next)
	if err != nil {
		return err
	}
	m.queueWrite(rel, target, missing, local, data, state, metadata, before != m.issues)
	return nil
}
