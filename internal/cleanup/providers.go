package cleanup

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/eng618/eng/internal/execx"
)

type provider struct {
	id, label                        string
	routine                          bool
	command, help, feature, location string
}

var providers = []provider{
	{"npx", "Clear npx", true, "npm cache npx rm --force", "npm cache --help", "npx rm", "npm config get cache"},
	{
		"npm",
		"Clear npm packages",
		false,
		"npm cache clean --force",
		"npm cache --help",
		"clean",
		"npm config get cache",
	},
	{
		"go-build",
		"Clear Go build and test cache",
		true,
		"go clean -cache -testcache",
		"go help clean",
		"-testcache",
		"go env GOCACHE",
	},
	{
		"go-modules",
		"Clear downloaded Go modules",
		false,
		"go clean -modcache",
		"go help clean",
		"-modcache",
		"go env GOMODCACHE",
	},
	{
		"golangci-lint",
		"Clear golangci-lint",
		true,
		"golangci-lint cache clean",
		"golangci-lint cache --help",
		"clean",
		"golangci-lint cache status",
	},
	{"dart", "Prune Dart pub packages", true, "dart pub cache gc --force", "dart pub cache --help", "gc", ""},
	{"bun", "Prune Bun packages", true, "bun pm cache prune", "bun pm --help", "cache prune", "bun pm cache"},
	{"pnpm", "Prune pnpm store", true, "pnpm store prune", "pnpm help store", "prune", "pnpm store path"},
	{
		"pip",
		"Clear pip cache",
		false,
		"python3 -m pip cache purge",
		"python3 -m pip cache --help",
		"purge",
		"python3 -m pip cache dir",
	},
	{"uv", "Prune uv cache", true, "uv cache prune", "uv cache --help", "prune", "uv cache dir"},
	{"xcode-derived-data", "Clear Xcode DerivedData", false, "", "", "", ""},
}

// Commands contain only constant arguments. Keep discovery separate from mutation.
var probe = func(parent context.Context, command string) (string, error) {
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	args := strings.Fields(command)
	tool := args[0]
	// Flutter's dart launcher updates engine files even for help. Probe the SDK directly.
	if tool == "dart" {
		path, err := lookPath(tool)
		if err != nil {
			return "", err
		}
		if filepath.Base(filepath.Dir(path)) == "shims" {
			out, err := execx.CommandContext(ctx, "asdf", "which", "dart").Output()
			if err != nil {
				return "", err
			}
			path = strings.TrimSpace(string(out))
		}
		if resolved, err := filepath.EvalSymlinks(path); err == nil {
			path = resolved
		}
		sdk := filepath.Join(filepath.Dir(path), "cache/dart-sdk/bin/dart")
		if _, err := os.Stat(sdk); err == nil {
			path = sdk
		}
		tool = path
	}
	cmd := execx.CommandContext(ctx, tool, args[1:]...)
	cmd.Env = append(
		os.Environ(),
		"npm_config_logs_max=0",
		"npm_config_update_notifier=false",
		"GOTOOLCHAIN=local",
		"PYTHONDONTWRITEBYTECODE=1",
		"HOMEBREW_NO_AUTO_UPDATE=1",
		"COREPACK_ENABLE_NETWORK=0",
		"DART_SUPPRESS_ANALYTICS=true",
		"CI=true",
		"FLUTTER_SUPPRESS_ANALYTICS=true",
	)
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

var runCacheCommand = func(command string) error {
	args := strings.Fields(command)
	cmd := execCommand(args[0], args[1:]...)
	if args[0] == "go" {
		cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", command, err)
	}
	return nil
}

func (p provider) cachePath(ctx context.Context, home string) (string, error) {
	if p.id == "dart" {
		if path := os.Getenv("PUB_CACHE"); path != "" {
			return path, nil
		}
		return filepath.Join(home, ".pub-cache"), nil
	}
	path, err := probe(ctx, p.location)
	if err != nil || !filepath.IsAbs(path) && p.id != "golangci-lint" {
		return "", fmt.Errorf("cannot resolve %s", p.location)
	}
	switch p.id {
	case "npm":
		path = filepath.Join(path, "_cacache")
	case "npx":
		path = filepath.Join(path, "_npx")
	case "golangci-lint":
		line, _, _ := strings.Cut(path, "\n")
		path = strings.TrimSpace(strings.TrimPrefix(line, "Dir:"))
	}
	return path, nil
}

func validateCache(home, path string) error {
	if !filepath.IsAbs(home) || home == "/" || !filepath.IsAbs(path) || filepath.Clean(home) != home ||
		filepath.Clean(path) != path ||
		strings.ContainsAny(path, "\r\n") {
		return fmt.Errorf("invalid cache location")
	}
	rel, err := filepath.Rel(path, home)
	if err != nil || filepath.IsLocal(rel) || filepath.Dir(path) == "/" {
		return fmt.Errorf("unsafe cache location %q", path)
	}
	for dir := path; dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		info, err := os.Lstat(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || !info.IsDir() {
			return fmt.Errorf("unsafe directory or symlink %q", dir)
		}
	}
	return nil
}

const derivedData = "Library/Developer/Xcode/DerivedData"

func clearDerivedData(home string) error {
	path := filepath.Join(home, derivedData)
	if err := validateCache(home, path); err != nil {
		return err
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return err
	}
	defer root.Close()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := root.RemoveAll(entry.Name()); err != nil {
			return err
		}
	}
	return nil
}

func (p provider) discover(ctx context.Context, home, platform string) (CleanupTask, error) {
	t := CleanupTask{
		ID:       p.id,
		Label:    p.label,
		Category: "Developer tools",
		optional: true,
		full:     !p.routine || p.id == "go-build" || p.id == "npx" || p.id == "golangci-lint",
	}
	if p.id == "xcode-derived-data" {
		t.Category = "macOS"
		t.path = filepath.Join(home, derivedData)
		if _, err := os.Lstat(t.path); platform != "darwin" || err != nil {
			return t, fmt.Errorf("DerivedData unavailable")
		}
		t.Execute = func(SystemCleanOptions) (int64, string, error) { return 0, "", clearDerivedData(home) }
	} else {
		tool := strings.Fields(p.command)[0]
		if _, err := lookPath(tool); err != nil {
			return t, fmt.Errorf("%s not installed", tool)
		}
		help, err := probe(ctx, p.help)
		if err != nil || !strings.Contains(help, p.feature) {
			return t, fmt.Errorf("%s does not advertise %q", tool, p.feature)
		}
		t.path, err = p.cachePath(ctx, home)
		if err != nil {
			return t, err
		}
		t.Execute = func(SystemCleanOptions) (int64, string, error) {
			path, err := p.cachePath(ctx, home)
			if err != nil || path != t.path {
				return 0, "", fmt.Errorf("cache location changed")
			}
			if err := p.validate(home, path); err != nil {
				return 0, "", err
			}
			return 0, "", runCacheCommand(p.command)
		}
	}
	return t, p.validate(home, t.path)
}

// ValidateCacheIDs checks cache names without probing the current machine.
func ValidateCacheIDs(ids []string) error {
	for _, id := range ids {
		if !slices.ContainsFunc(providers, func(p provider) bool { return p.id == id }) {
			return fmt.Errorf("unknown cache ID %q", id)
		}
	}
	return nil
}

func developerTasks(
	ctx context.Context, opts SystemCleanOptions, platform string, skip func(string, error),
) ([]CleanupTask, error) {
	if err := ValidateCacheIDs(opts.Only); err != nil {
		return nil, err
	}
	home, err := userHomeDir()
	if err != nil {
		return nil, err
	}
	var tasks []CleanupTask
	for _, p := range providers {
		if opts.DevCaches && !p.routine || len(opts.Only) > 0 && !slices.Contains(opts.Only, p.id) {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		t, err := p.discover(ctx, home, platform)
		if err != nil {
			skip(p.id, err)
			continue
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

// These native commands can remove entire directories named by environment variables.
// Require a recognizable cache before allowing a nonempty directory to be cleared.
func (p provider) validate(home, path string) error {
	if err := validateCache(home, path); err != nil {
		return err
	}
	if p.id != "go-modules" && p.id != "golangci-lint" {
		return nil
	}
	entries, err := os.ReadDir(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil || len(entries) == 0 {
		return err
	}
	if p.id == "go-modules" {
		for _, entry := range entries {
			if !entry.IsDir() {
				return fmt.Errorf("unexpected file in module cache %q", path)
			}
		}
		for _, subdir := range []string{"cache", "cache/download"} {
			if info, err := os.Lstat(filepath.Join(path, subdir)); err != nil || !info.IsDir() {
				return fmt.Errorf("unrecognized module cache %q", path)
			}
		}
		tools, err := os.ReadDir(filepath.Join(path, "golang.org"))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		for _, tool := range tools {
			if strings.HasPrefix(tool.Name(), "toolchain@") {
				return fmt.Errorf("module cache contains Go toolchains")
			}
		}
		return nil
	}
	for _, entry := range entries {
		name := entry.Name()
		if name == "trim.txt" || name == "README" {
			continue
		}
		if len(name) != 2 || strings.Trim(name, "0123456789abcdef") != "" || !entry.IsDir() {
			return fmt.Errorf("unrecognized lint cache %q", path)
		}
	}
	return nil
}
