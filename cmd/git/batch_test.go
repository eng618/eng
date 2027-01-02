package git

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/eng618/eng/internal/log"
)

func TestBatchSummary(t *testing.T) {
	var buf bytes.Buffer
	log.SetWriters(&buf, &buf)
	defer log.ResetWriters()
	repos := []string{"/work/api", "/work/cli", "/work/ui"}
	printBatchSummary("Sync", repos, []batchResult{{failedStage: "fetch"}, {dirty: true}, {}}, false)
	require.Contains(t, buf.String(), "1 successful, 1 failed, 1 skipped")
	require.Contains(t, buf.String(), "api: fetch failed")
	require.Contains(t, buf.String(), "cli: pull skipped")
	require.NotContains(t, buf.String(), "/work/")
	buf.Reset()
	printBatchSummary("Push", repos, []batchResult{{current: true}, {}, {failedStage: "unpushed check"}}, true)
	require.Contains(t, buf.String(), "Push preview: 1 planned, 1 failed, 1 skipped")
	require.Contains(t, buf.String(), "ui: unpushed check failed")
}
