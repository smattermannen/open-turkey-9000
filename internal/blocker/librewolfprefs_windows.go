package blocker

import (
	"path/filepath"

	"github.com/smattermannen/kc9k/internal/platform"
)

// oldOverridesDir held an earlier build's cleaned overrides copies.
var oldOverridesDir = filepath.Join(platform.ShareDir, "librewolf")
