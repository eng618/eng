package config

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/spf13/viper"

	"github.com/eng618/eng/internal/paths"
)

// CleanupProfile stores cache IDs only. Approval is always a runtime decision.
type CleanupProfile struct {
	Name string   `mapstructure:"name" yaml:"name"`
	Only []string `mapstructure:"only" yaml:"only"`
}

var profileName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)

// CleanupProfiles reads profiles without initialization, migration or environment overrides.
func CleanupProfiles(path string) ([]CleanupProfile, error) {
	_, profiles, err := loadProfiles(path)
	return profiles, err
}

func loadProfiles(path string) (*viper.Viper, []CleanupProfile, error) {
	v := viper.New()
	v.SetConfigType("yaml")
	if path != "" {
		v.SetConfigFile(path)
	} else {
		home, err := paths.Home()
		if err != nil {
			return nil, nil, err
		}
		v.AddConfigPath(home)
		v.SetConfigName(".eng")
	}
	if err := v.ReadInConfig(); err != nil {
		var missing viper.ConfigFileNotFoundError
		if errors.As(err, &missing) || errors.Is(err, os.ErrNotExist) {
			return v, nil, nil
		}
		return nil, nil, fmt.Errorf("read cleanup profiles: %w", err)
	}
	var profiles []CleanupProfile
	if err := v.UnmarshalKey("cleanup_profiles", &profiles); err != nil {
		return nil, nil, fmt.Errorf("decode cleanup profiles: %w", err)
	}
	return v, profiles, nil
}

// UpdateCleanupProfile saves a selection or removes it when ids is nil.
func UpdateCleanupProfile(path, name string, ids []string) error {
	if !profileName.MatchString(name) {
		return fmt.Errorf("invalid profile name: use letters, digits, - or _ starting with a letter or digit")
	}
	v, profiles, err := loadProfiles(path)
	if err != nil {
		return err
	}
	index := slices.IndexFunc(profiles, func(p CleanupProfile) bool { return strings.EqualFold(p.Name, name) })
	switch {
	case ids == nil:
		if index < 0 {
			return fmt.Errorf("unknown cleanup profile %q", name)
		}
		profiles = slices.Delete(profiles, index, index+1)
	case len(ids) == 0:
		return fmt.Errorf("profile requires at least one cache ID")
	case index >= 0:
		profiles[index] = CleanupProfile{Name: name, Only: ids}
	default:
		profiles = append(profiles, CleanupProfile{Name: name, Only: ids})
	}
	v.Set("cleanup_profiles", profiles)
	if path == "" {
		path = v.ConfigFileUsed()
	}
	if path == "" {
		path = DefaultConfigPath()
	}
	return v.WriteConfigAs(path)
}
