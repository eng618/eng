package cleanup

import (
	"cmp"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/dustin/go-humanize"

	"github.com/eng618/eng/internal/asdf"
	"github.com/eng618/eng/internal/log"
)

const unknown int64 = -1

func directorySize(path string) int64 {
	if !filepath.IsAbs(path) || path == "/" {
		return unknown
	}
	var total int64
	err := filepath.WalkDir(path, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			info, err := d.Info()
			if err != nil {
				return err
			}
			total += info.Size()
		}
		return nil
	})
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		return unknown
	}
	return total
}

func sizeText(n int64) string {
	if n < 0 {
		return "unknown"
	}
	return humanize.IBytes(uint64(n))
}

func dockerUsage() (int64, int64) {
	out, err := probe("docker system df --format {{.Size}}|{{.Reclaimable}}")
	if err != nil || out == "" {
		return unknown, unknown
	}
	var size, estimate int64
	for line := range strings.SplitSeq(out, "\n") {
		used, free, _ := strings.Cut(line, "|")
		free, _, _ = strings.Cut(free, " (")
		a, err1 := humanize.ParseBytes(used)
		b, err2 := humanize.ParseBytes(free)
		if err1 != nil || err2 != nil {
			return unknown, unknown
		}
		size += int64(a)
		estimate += int64(b)
	}
	return size, estimate
}

func (t *CleanupTask) measure() {
	t.size, t.estimate = directorySize(t.path), unknown
	if t.full {
		t.estimate = t.size
	}
	if t.ID == "docker" {
		t.size, t.estimate = dockerUsage()
	}
}

func showInventory(title string, tasks []CleanupTask) {
	slices.SortStableFunc(tasks, func(a, b CleanupTask) int { return cmp.Compare(b.size, a.size) })
	log.Console("\n%s\n%-24s %12s %16s  %s\n", title, "ID", "Stored", "Est. reclaimable", "Description")
	for _, t := range tasks {
		if t.optional {
			t.Label = "[optional] " + t.Label
		}
		estimate := sizeText(t.estimate)
		if t.Category == "" {
			estimate = "—"
		}
		log.Console("%-24s %12s %16s  %s\n", t.ID, sizeText(t.size), estimate, t.Label)
	}
}

func showInformation(platform string, tasks []CleanupTask) {
	home, err := userHomeDir()
	if err != nil {
		return
	}
	var info []CleanupTask
	add := func(id, label, path string) {
		if _, err := os.Lstat(path); os.IsNotExist(err) {
			return
		}
		info = append(info, CleanupTask{ID: id, Label: label, size: directorySize(path)})
	}
	cache, _ := os.UserCacheDir()
	add("app-caches", "Application caches", cache)
	add("runtimes", "asdf runtimes", filepath.Join(asdf.GetASDFDataDir(home), "installs"))
	add("rust", "Rust toolchains", filepath.Join(home, ".rustup/toolchains"))
	if platform == "darwin" {
		add("swift", "Swift toolchains", filepath.Join(home, "Library/Developer/Toolchains"))
		add("system-swift", "System toolchains", "/Library/Developer/Toolchains")
		add("simulators", "CoreSimulator devices", filepath.Join(home, "Library/Developer/CoreSimulator/Devices"))
		add("archives", "Xcode archives", filepath.Join(home, "Library/Developer/Xcode/Archives"))
		add("swiftly", "Swiftly toolchains", filepath.Join(home, ".swiftly/toolchains"))
	}
	for _, t := range tasks {
		if t.ID == "docker" {
			info = append(info, CleanupTask{ID: "docker", Label: "Docker engine storage", size: t.size})
		}
	}
	showInventory("Information only (sizes may overlap)", info)
}
