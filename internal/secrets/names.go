package secrets

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/eng618/eng/internal/log"
)

var standardName = regexp.MustCompile(`^(shared|work|server)/[a-z0-9]+(_[a-z0-9]+)*/[a-z0-9]+(_[a-z0-9]+)*$`)

// LoadNames translates stable manifest identifiers without changing local keys or fingerprints.
func LoadNames(path string) (map[string]string, error) {
	data, err := os.ReadFile(filepath.Join(filepath.Dir(path), "names.map"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	used := map[string]bool{}
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		old, name, ok := strings.Cut(line, "|")
		if !ok || old == "" || !standardName.MatchString(name) || names[old] != "" || used[name] {
			return nil, fmt.Errorf("invalid or duplicate names.map entry on line %d", i+1)
		}
		names[old] = name
		used[name] = true
	}
	for old, name := range names {
		if old != name && used[old] {
			return nil, errors.New("ambiguous alias in names.map")
		}
	}
	return names, nil
}

func (m *Managed) canonical(id string) string {
	if name := m.names[id]; name != "" {
		return name
	}
	return id
}

func (m *Managed) resolveNames(remote map[string]bwsSecret) error {
	for old, name := range m.names {
		if old == name {
			continue
		}
		if secret, ok := remote[name]; ok {
			if _, duplicate := remote[old]; duplicate {
				return fmt.Errorf("both old and new names exist for %s", name)
			}
			remote[old] = secret
		}
	}
	return nil
}

// EditRawMapping edits only the explicit binding. Values never pass through command arguments.
func EditRawMapping(
	root, branch, action, name string,
	dry bool,
	check func(string) error,
	confirm func(string, bool) (bool, error),
) error {
	if !standardName.MatchString(name) {
		return errors.New("expected shared, work or server followed by /app/field in lowercase snake_case")
	}
	scope, _, _ := strings.Cut(name, "/")
	if branch != "main" && branch != "work" && branch != "server" {
		return errors.New("unknown dotfiles branch")
	}
	if scope != "shared" && scope != branch {
		return fmt.Errorf("switch to %s before editing this scope", scope)
	}
	if scope == "shared" && branch != "main" {
		return errors.New("edit shared mappings on main")
	}
	path, err := safeTarget(root, "bin/secrets/"+scope+".manifest")
	if err != nil {
		return err
	}
	original, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	aliases, err := LoadNames(path)
	if err != nil {
		return err
	}
	if migrated := aliases[name]; migrated != "" && migrated != name {
		return fmt.Errorf("use %s instead", migrated)
	}
	dest := ".config/eng/dotfiles/" + name
	changed, err := editLines(string(original), action, name, dest, aliases)
	if err != nil {
		return err
	}
	if action == "add" {
		if _, err = safeTarget(root, dest); err != nil {
			return err
		}
		if err = check(dest); err != nil {
			return err
		}
	}
	log.Message("%s %s in %s", action, name, path)
	if action == "add" {
		log.Message("Destination: %s", dest)
	}
	if dry {
		return nil
	}
	yes, err := confirm("Change this manifest only?", false)
	if err != nil {
		return err
	}
	if !yes {
		return errors.New("manifest edit canceled")
	}
	current, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(current, original) {
		return errors.New("manifest changed during review")
	}
	if err = atomicWrite(path, []byte(changed)); err != nil {
		return err
	}
	log.Success("Mapping saved. Stage the manifest and run eng cfg secrets audit.")
	return nil
}

func editLines(text, action, name, dest string, aliases map[string]string) (string, error) {
	lines := strings.SplitAfter(text, "\n")
	found := false
	for i, line := range lines {
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "#") {
			continue
		}
		parts := strings.Split(trim, "|")
		if len(parts) != 3 {
			return "", errors.New("malformed manifest")
		}
		if action == "add" && strings.TrimPrefix(strings.TrimPrefix(parts[0], "@raw:"), "@template:") == dest {
			return "", errors.New("destination already managed")
		}
		for _, key := range strings.Split(parts[2], ",") {
			old := parts[1] + "/" + key
			if old != name && aliases[old] != name {
				continue
			}
			if action != "remove" || found {
				return "", errors.New("duplicate mapping")
			}
			if !strings.HasPrefix(parts[0], "@raw:") || strings.Contains(parts[2], ",") {
				return "", errors.New("edit structured mappings and templates together manually")
			}
			lines[i] = ""
			found = true
		}
	}
	if action == "remove" {
		if !found {
			return "", errors.New("mapping not found")
		}
		return strings.Join(lines, ""), nil
	}
	if action != "add" {
		return "", errors.New("invalid operation")
	}
	i := strings.LastIndexByte(name, '/')
	return strings.TrimRight(text, "\n") + "\n@raw:" + dest + "|" + name[:i] + "|" + name[i+1:] + "\n", nil
}
