package git

import (
	"fmt"
	"path/filepath"

	"github.com/eng618/eng/internal/log"
)

// Each worker owns its repository's slot. Read results only after all workers finish.
type batchResult struct {
	failedStage string
	dirty       bool
	current     bool
}

func printBatchSummary(action string, repos []string, results []batchResult, dryRun bool) {
	var failed, skipped int
	for _, result := range results {
		switch {
		case result.failedStage != "":
			failed++
		case result.dirty || result.current:
			skipped++
		}
	}
	label := "successful"
	if dryRun {
		action += " preview"
		label = "planned"
	}
	summary := fmt.Sprintf("%s: %d %s, %d failed, %d skipped across %d repositories.",
		action, len(repos)-failed-skipped, label, failed, skipped, len(repos))
	if failed > 0 || skipped > 0 {
		log.Info("%s", summary)
	} else {
		log.Success("%s", summary)
	}
	for i, result := range results {
		name := filepath.Base(repos[i])
		switch {
		case result.failedStage != "":
			log.Error("  %s: %s failed", name, result.failedStage)
		case result.dirty:
			log.Warn("  %s: pull skipped (uncommitted changes)", name)
		}
	}
}
