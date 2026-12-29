package secrets

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

var placeholder = regexp.MustCompile(`\{\{ secret "([^"]+)" \}\}`)

// renderStatic only substitutes declared values. It never evaluates template code.
func renderStatic(path, prefix string, values map[string]string) ([]byte, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	ext := filepath.Ext(strings.TrimSuffix(path, ".tmpl"))
	seen := map[string]bool{}
	invalid := false
	result := placeholder.ReplaceAllStringFunc(string(src), func(tag string) string {
		name := placeholder.FindStringSubmatch(tag)[1]
		key, ok := strings.CutPrefix(name, prefix+"/")
		value, exists := values[key]
		if !ok || !exists {
			invalid = true
			return ""
		}
		seen[key] = true
		if ext == ".xml" {
			var buf bytes.Buffer
			if xml.EscapeText(&buf, []byte(value)) != nil {
				invalid = true
			}
			return buf.String()
		}
		encoded, e := json.Marshal(value)
		if e != nil {
			invalid = true
		}
		return string(encoded)
	})
	if invalid || len(seen) != len(values) {
		return nil, errors.New("template and manifest keys differ")
	}
	data := []byte(result)
	var parsed any
	switch ext {
	case ".json":
		invalid = !json.Valid(data)
	case ".yaml", ".yml":
		invalid = yaml.Unmarshal(data, &parsed) != nil
	case ".xml":
		invalid = xml.Unmarshal(data, new(struct{})) != nil
	default:
		return nil, errors.New("unsupported template extension")
	}
	if invalid {
		return nil, errors.New("invalid rendered configuration")
	}
	return data, nil
}
