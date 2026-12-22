package project

import (
	"errors"
	"fmt"
	"path/filepath"
	"sort"

	"github.com/eng618/eng/internal/log"
	"github.com/eng618/eng/internal/repo"
)

// clobberedRepo holds metadata for a repository that hit a tag clobber error
// during a concurrent batch so it can be confirmed sequentially afterward.
type clobberedRepo struct {
	projectName  string
	repoPath     string
	fullRepoPath string
}

func (c clobberedRepo) displayName() string {
	if c.projectName != "" {
		return filepath.Join(c.projectName, c.repoPath)
	}
	return c.repoPath
}

func isTagClobberError(err error) bool {
	var clobberErr *repo.TagClobberError
	return errors.As(err, &clobberErr)
}

func pullClobberPrompt(name string) string {
	return fmt.Sprintf("Tag conflict on pull for %s. Overwrite local tags with remote tags and retry?", name)
}

// resolveClobberedRepos prompts sequentially for repositories that hit tag
// clobber errors during a concurrent batch. Running prompts after the worker
// pool stops prevents concurrent TUI forms and spinner output from colliding.
// Returns true if prompting was aborted by a prompt error (e.g. Ctrl+C).
func resolveClobberedRepos(
	repos []clobberedRepo,
	promptFn func(displayName string) string,
	applyFn func(item clobberedRepo),
	declineFn func(item clobberedRepo),
) bool {
	if len(repos) == 0 {
		return false
	}

	sort.Slice(repos, func(i, j int) bool {
		return repos[i].displayName() < repos[j].displayName()
	})

	log.Info("")
	log.Warn(
		"Tag clobber detected in %d repository(ies) (use --yes or --force to auto-overwrite):",
		len(repos),
	)

	for i, item := range repos {
		proceed, promptErr := ConfirmPrompt(promptFn(item.displayName()), false)
		if promptErr != nil {
			log.Warn("Tag overwrite prompt interrupted (%s); skipping remaining repositories.", promptErr)
			for _, rem := range repos[i:] {
				declineFn(rem)
			}
			return true
		}
		if !proceed {
			log.Warn("Skipped tag overwrite for %s", item.displayName())
			declineFn(item)
			continue
		}
		applyFn(item)
	}
	return false
}
