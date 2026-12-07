package tone

import (
	"testing"

	"github.com/1Vewton/structdisplay/pkg/display"
	"github.com/yukumo-group/phontx/pkg/aqdata"
)

// TestYAMLConvertion tests the convertion of yaml data to raw tone
func TestYAMLConvertion(t *testing.T) {
	t.Parallel()
	expectedData := NewData().SetAq1Preset(
		aqdata.Aq1F1,
	).SetAq2Preset(
		aqdata.Aq2AqYukkuri,
	).SetAq10Preset(
		aqdata.Aq10F1,
	)
	readData, err := RawYAMLFileToPhontx(
		"testdata/testdata.yaml",
	)
	if err != nil {
		t.Fatal(err)
	}
	isDataEquals := expectedData.Equals(
		readData,
	)
	if !isDataEquals {
		testDisplayer := display.NewConverter().WithRecursionLimit(
			99,
		)
		dataDisplayedExpected, err := testDisplayer.ConvertAnyData(
			"ExpectedData",
			"",
			expectedData,
			0,
		)
		if err != nil {
			t.Fatal(err)
		}
		dataDisplayedFetched, err := testDisplayer.ConvertAnyData(
			"ExpectedData",
			"",
			readData,
			0,
		)
		if err != nil {
			t.Fatal(err)
		}
		t.Error(dataDisplayedExpected)
		t.Error(dataDisplayedFetched)
		t.Fatal(
			"fetched datas are not equal",
		)
	}
}

// TestFromToneToYAML tests the converting from tone to yaml
func TestFromToneToYAML(t *testing.T) {
	t.Parallel()
	const testDataFilePath string = "./testdata/testdata.yaml"
	rawTone, err := NewRawToneFromYAML(
		testDataFilePath,
	)
	if err != nil {
		t.Fatal(err)
	}
	convertedTone, err := rawTone.FromRawToneToPhontx()
	if err != nil {
		t.Fatal(err)
	}
	rawToneAgain, err := convertedTone.FromToneToRaw()
	if err != nil {
		t.Fatal(err)
	}
	convertedAgainTone, err := rawToneAgain.FromRawToneToPhontx()
	if err != nil {
		t.Fatal(err)
	}
	isConvertedAgainToneSame := convertedTone.Equals(convertedAgainTone)
	if !isConvertedAgainToneSame {
		t.Fatal(
			"the tone is not the same after converted twice",
		)
	}
}
