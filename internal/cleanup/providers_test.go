package cleanup

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/eng618/eng/internal/execx"
	"github.com/eng618/eng/internal/log"
	"github.com/eng618/eng/internal/sysinfo"
	"github.com/eng618/eng/internal/ui"
)

func fakeHost(t *testing.T) (string, *[]string) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	t.Setenv("HOME", home)
	t.Setenv("ASDF_DATA_DIR", filepath.Join(home, "asdf"))
	t.Setenv("PUB_CACHE", filepath.Join(home, "pub"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "caches"))
	origProbe, origRun, origLook, origHome := probe, runCacheCommand, lookPath, userHomeDir
	origPrompt, origProgress, origDistro, origExec := MultiSelectPrompt, ui.DisableProgress, detectDistro, execCommand
	t.Cleanup(func() {
		probe, runCacheCommand, lookPath, userHomeDir = origProbe, origRun, origLook, origHome
		MultiSelectPrompt, ui.DisableProgress, detectDistro, execCommand = origPrompt, origProgress, origDistro, origExec
	})
	ui.DisableProgress = true
	detectDistro = func() sysinfo.DistroInfo { return sysinfo.DistroInfo{RawOS: "darwin"} }
	userHomeDir = func() (string, error) { return home, nil }
	lookPath = func(name string) (string, error) { return name, nil }
	execCommand = func(name string, args ...string) *execx.Cmd {
		require.Equal(t, "docker", name)
		require.Equal(t, "info", args[0])
		return execx.Command("true")
	}
	MultiSelectPrompt = nil
	probe = func(_ context.Context, command string) (string, error) {
		switch command {
		case "npm cache --help":
			return "npm cache npx rm\nnpm cache clean", nil
		case "go help clean":
			return "-cache -testcache -modcache", nil
		case "golangci-lint cache --help":
			return "clean", nil
		case "dart pub cache --help":
			return "gc", nil
		case "bun pm --help":
			return "cache prune", nil
		case "pnpm help store", "uv cache --help":
			return "prune", nil
		case "python3 -m pip cache --help":
			return "purge", nil
		case "docker info --format {{.ServerVersion}}":
			return "1.0", nil
		case "docker system df --format {{.Size}}|{{.Reclaimable}}":
			return "1GB|500MB (50%)", nil
		case "golangci-lint cache status":
			return "Dir: " + filepath.Join(home, "lint") + "\nSize: 20MB", nil
		case "npm config get cache",
			"go env GOCACHE",
			"go env GOMODCACHE",
			"bun pm cache",
			"pnpm store path",
			"python3 -m pip cache dir",
			"uv cache dir":
			return filepath.Join(home, command), nil
		default:
			t.Fatalf("unexpected probe %s", command)
			return "", nil
		}
	}
	var calls []string
	runCacheCommand = func(command string) error { calls = append(calls, command); return nil }
	return home, &calls
}

func TestScopes(t *testing.T) {
	routine := []string{
		"npm cache npx rm --force",
		"go clean -cache -testcache",
		"golangci-lint cache clean",
		"dart pub cache gc --force",
		"bun pm cache prune",
		"pnpm store prune",
		"uv cache prune",
	}
	for _, tc := range []struct {
		name string
		opts SystemCleanOptions
		want []string
	}{
		{"legacy", SystemCleanOptions{}, nil},
		{"routine", SystemCleanOptions{DevCaches: true, Docker: true, Brew: true}, routine},
		{"explicit", SystemCleanOptions{Docker: true, Only: []string{"npm", "go-modules", "pip"}}, []string{"npm cache clean --force", "go clean -modcache", "python3 -m pip cache purge"}},
		{"scan", SystemCleanOptions{Scan: true, Docker: true}, nil},
		{"dry", SystemCleanOptions{DryRun: true, Docker: true}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, calls := fakeHost(t)
			file := filepath.Join(home, derivedData, "keep")
			require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o700))
			require.NoError(t, os.WriteFile(file, []byte("data"), 0o600))
			var buf bytes.Buffer
			log.SetWriters(&buf, &buf)
			defer log.ResetWriters()
			tc.opts.AutoApprove = !tc.opts.Scan
			_, err := RunSystemCleanup(t.Context(), tc.opts)
			require.NoError(t, err)
			require.Equal(t, tc.want, *calls)
			require.FileExists(t, file)
			if tc.opts.Scan || tc.opts.DryRun {
				require.Contains(t, buf.String(), "Est. reclaimable")
				require.Contains(t, buf.String(), "Docker images")
				require.Contains(t, buf.String(), "[optional]")
				require.Equal(t, tc.opts.Scan, strings.Contains(buf.String(), "Information only"))
			}
		})
	}
}

func TestUnavailable(t *testing.T) {
	for _, mode := range []string{"missing", "unsupported", "unknown", "conflict", "empty"} {
		t.Run(mode, func(t *testing.T) {
			_, calls := fakeHost(t)
			opts := SystemCleanOptions{Only: []string{"npx"}, AutoApprove: true}
			switch mode {
			case "missing":
				lookPath = func(string) (string, error) { return "", os.ErrNotExist }
			case "unsupported":
				probe = func(context.Context, string) (string, error) { return "clean", nil }
			case "unknown":
				opts.Only = []string{"invalid"}
			case "conflict":
				opts.DevCaches = true
			case "empty":
				opts.Only = []string{}
			}
			_, err := RunSystemCleanup(t.Context(), opts)
			require.Error(t, err)
			require.Empty(t, *calls)
		})
	}
}

func TestPromptWaitsIndefinitelyByDefault(t *testing.T) {
	_, calls := fakeHost(t)
	MultiSelectPrompt = func(_ string, _, _ []string, timeout time.Duration) ([]string, error) {
		require.Zero(t, timeout)
		return nil, context.Canceled
	}
	_, err := RunSystemCleanup(t.Context(), SystemCleanOptions{Docker: true})
	require.ErrorIs(t, err, context.Canceled)
	require.Empty(t, *calls)
}

func TestPromptCancellationAndDockerDeselection(t *testing.T) {
	_, calls := fakeHost(t)
	opts := SystemCleanOptions{Docker: true, CleanupTimeout: 5}
	MultiSelectPrompt = func(_ string, options, defaults []string, timeout time.Duration) ([]string, error) {
		require.Equal(t, 5*time.Second, timeout)
		require.Len(t, defaults, 1)
		require.Contains(t, defaults[0], "Docker")
		require.Contains(t, options[0], "Clear npx")
		return defaults, context.DeadlineExceeded
	}
	_, err := RunSystemCleanup(t.Context(), opts)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.Empty(t, *calls)
	MultiSelectPrompt = func(_ string, options, _ []string, _ time.Duration) ([]string, error) { return options[:1], nil }
	_, err = RunSystemCleanup(t.Context(), opts)
	require.NoError(t, err)
	require.Equal(t, []string{"npm cache npx rm --force"}, *calls)
}

func TestPartialFailureAndSavings(t *testing.T) {
	home, _ := fakeHost(t)
	path := filepath.Join(home, "go env GOCACHE")
	require.NoError(t, os.Mkdir(path, 0o700))
	file := filepath.Join(path, "artifact")
	require.NoError(t, os.WriteFile(file, []byte("123456"), 0o600))
	runCacheCommand = func(command string) error {
		if strings.HasPrefix(command, "npm") {
			return errors.New("failed")
		}
		return os.Remove(file)
	}
	opts := SystemCleanOptions{Only: []string{"npx", "go-build"}, AutoApprove: true}
	report, err := RunSystemCleanup(t.Context(), opts)
	require.Error(t, err)
	require.Len(t, report.Items, 2)
	require.Equal(t, StatusFailed, report.Items[0].Status)
	require.EqualValues(t, 6, report.TotalFreedBytes)
}

func TestDerivedDataBoundary(t *testing.T) {
	home, _ := fakeHost(t)
	path := filepath.Join(home, derivedData)
	outside := filepath.Join(home, "Documents")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.Mkdir(outside, 0o700))
	marker := filepath.Join(outside, "marker")
	require.NoError(t, os.WriteFile(marker, []byte("keep"), 0o600))
	for _, bad := range []string{"", "/", home, filepath.Dir(home), home + "/../Documents"} {
		require.Error(t, validateCache(home, bad))
	}
	require.NoError(t, os.Symlink(outside, path))
	require.Error(t, clearDerivedData(home))
	require.NoError(t, os.Remove(path))
	require.NoError(t, os.Mkdir(path, 0o700))
	require.NoError(t, os.Symlink(outside, filepath.Join(path, "link")))
	require.NoError(t, os.WriteFile(filepath.Join(path, "artifact"), []byte("data"), 0o600))
	opts := SystemCleanOptions{Only: []string{"xcode-derived-data"}, AutoApprove: true}
	report, err := RunSystemCleanup(t.Context(), opts)
	require.NoError(t, err)
	require.EqualValues(t, 4, report.TotalFreedBytes)
	require.DirExists(t, path)
	require.FileExists(t, marker)
}

func TestNativeCacheBoundaries(t *testing.T) {
	home, _ := fakeHost(t)
	docs := filepath.Join(home, "Documents")
	require.NoError(t, os.Mkdir(docs, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(docs, "keep"), []byte("keep"), 0o600))
	for _, id := range []string{"go-modules", "golangci-lint"} {
		p := provider{id: id}
		require.Error(t, p.validate(home, docs))
	}
	docs = filepath.Join(home, "mod")
	require.NoError(t, os.MkdirAll(filepath.Join(docs, "cache/download"), 0o700))
	require.NoError(t, provider{id: "go-modules"}.validate(home, docs))
	require.NoError(t, os.MkdirAll(filepath.Join(docs, "golang.org/toolchain@v1"), 0o700))
	require.ErrorContains(t, provider{id: "go-modules"}.validate(home, docs), "toolchains")
}

func TestInventoryOrder(t *testing.T) {
	var buf bytes.Buffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()
	tasks := []CleanupTask{{ID: "small", size: 10}, {ID: "large", size: 90}, {ID: "missing", size: unknown}}
	showInventory("Storage", tasks)
	require.Equal(t, "large", tasks[0].ID)
	require.Equal(t, "missing", tasks[2].ID)
	require.Contains(t, buf.String(), "unknown")
	require.Equal(t, "go\n  1.0", inactiveVersions("go\n *2.0\n  1.0"))
}

func TestScopedPreview(t *testing.T) {
	_, calls := fakeHost(t)
	var buf bytes.Buffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()
	for _, opts := range []SystemCleanOptions{{DryRun: true}, {Scan: true}} {
		opts.Only = []string{"npx"}
		buf.Reset()
		_, err := RunSystemCleanup(t.Context(), opts)
		require.NoError(t, err)
		require.Contains(t, buf.String(), "npx")
		require.NotContains(t, buf.String(), "[optional]")
		look := lookPath
		lookPath = func(string) (string, error) { return "", os.ErrNotExist }
		_, err = RunSystemCleanup(t.Context(), opts)
		lookPath = look
		require.ErrorContains(t, err, "unavailable")
		require.Empty(t, *calls)
	}
}

func TestCancelScanBeforeSelection(t *testing.T) {
	for _, stage := range []string{"discovery", "measurement"} {
		t.Run(stage, func(t *testing.T) {
			_, calls := fakeHost(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			original := probe
			probe = func(parent context.Context, command string) (string, error) {
				if stage == "discovery" || strings.HasPrefix(command, "docker system df") {
					cancel()
					return "", parent.Err()
				}
				return original(parent, command)
			}
			MultiSelectPrompt = func(string, []string, []string, time.Duration) ([]string, error) {
				t.Fatal("unexpected prompt after scan cancellation")
				return nil, nil
			}
			_, err := RunSystemCleanup(ctx, SystemCleanOptions{Docker: true})
			require.ErrorIs(t, err, context.Canceled)
			require.Empty(t, *calls)
		})
	}
}

func TestCanceledSizeIsUnknown(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	require.Equal(t, unknown, directorySize(ctx, root))
	require.Zero(t, directorySize(t.Context(), root))
}

func BenchmarkDirectorySize(b *testing.B) {
	root := b.TempDir()
	for i := range 1000 {
		if err := os.WriteFile(filepath.Join(root, strconv.Itoa(i)), []byte("cache"), 0o600); err != nil {
			b.Fatal(err)
		}
	}
	for b.Loop() {
		if size := directorySize(b.Context(), root); size != 5000 {
			b.Fatal(size)
		}
	}
}
