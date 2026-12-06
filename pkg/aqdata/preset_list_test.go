package aqdata

import (
	"testing"
)

// TestCopy tests the data copying
func TestCopy(t *testing.T) {
	t.Parallel()
	copiedPreset := CopyPresetLike(
		Aq1F1,
	)
	isPresetsEqualAfterCopy := IsPresetsEqual(
		&copiedPreset,
		&Aq1F1,
	)
	if !isPresetsEqualAfterCopy {
		t.Fatal(
			"presets are not the same after copying",
		)
	}
}
