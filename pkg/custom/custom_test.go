package custom

import (
	"testing"
)

// TestAq10CustomToneSetting tests the setting for Aq10CustomTone
func TestAq10CustomToneSetting(t *testing.T) {
	t.Parallel()
	expectedCfg1 := &Aq10CustomTone{
		Base: 0,
		FSC:  150,
		LMD:  150,
	}
	expectedCfg2 := &Aq10CustomTone{
		Base: 0,
		FSC:  50,
		LMD:  200,
	}
	cfg1 := NewAq10CustomTone().WithBase(
		F1E,
	).WithFSC(
		150,
	).WithLMD(
		150,
	)
	if !cfg1.Equals(expectedCfg1) {
		t.Error(
			"there is a problem in setting config",
		)
	}
	cfg2 := NewAq10CustomTone().WithBase(
		F1E,
	).WithFSC(
		1,
	).WithLMD(
		114514,
	)
	if !cfg2.Equals(expectedCfg2) {
		t.Error(
			"there is a problem in setting config",
		)
	}
}

// TestCopying tests the copying for data of the custom tone
func TestCopying(t *testing.T) {
	t.Parallel()
	newTone := NewAq10CustomTone().WithBase(
		F1E,
	).WithFSC(
		150,
	).WithLMD(
		150,
	).WithPitch(
		100,
	)
	copiedTone := newTone.Copy()
	isCopiedEqual := copiedTone.Equals(
		newTone,
	)
	if !isCopiedEqual {
		t.Error(*newTone)
		t.Error(*copiedTone)
		t.Fatal(
			"the copied tone is not equal to the original tone",
		)
	}
}
