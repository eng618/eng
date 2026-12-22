package clean

import (
	"github.com/eng618/eng/internal/cleanup"
	"github.com/eng618/eng/internal/ui"
)

func init() {
	cleanup.MultiSelectPrompt = ui.MultiSelectWithTimeout
}
