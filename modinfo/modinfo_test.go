package modinfo

import (
	"slices"
	"testing"
)

func TestParseReadsAnyKeyCaseAndLenientJSON(t *testing.T) {
	info, err := Parse([]byte(`{
		// The game reads this with Newtonsoft, which takes comments and trailing commas.
		"Type": "code", "ModID": "carryon", "Name": "Carry On", "Version": "1.14.3",
		"authors": ["copygirl", "Nikea"],
		"Dependencies": { "game": "1.22.0", "VSImGui": "" },
	}`))
	if err != nil || info.Name != "Carry On" || info.ModID != "carryon" || info.Version != "1.14.3" ||
		!slices.Equal(info.Authors, []string{"copygirl", "Nikea"}) || !slices.Equal(info.Dependencies, []string{"game", "vsimgui"}) || info.GameVersion != "1.22.0" {
		t.Fatalf("info = %+v, %v", info, err)
	}
}

func TestParseReadsANumberAsItsText(t *testing.T) {
	info, err := Parse([]byte(`{"modid": "a", "version": 1.2}`))
	if err != nil || info.Version != "1.2" {
		t.Fatalf("info = %+v, %v", info, err)
	}
}

func TestParseReadsANumericGameVersion(t *testing.T) {
	info, err := Parse([]byte(`{"dependencies":{"game":1.21}}`))
	if err != nil || info.GameVersion != "1.21" {
		t.Fatalf("info = %+v, %v", info, err)
	}
}

func TestParseTrimsWildcardGameVersion(t *testing.T) {
	info, err := Parse([]byte(`{"dependencies":{"game":" * "}}`))
	if err != nil || info.GameVersion != "" {
		t.Fatalf("info = %+v, %v", info, err)
	}
}

func TestParseDuplicateModIDCaseIsDeterministic(t *testing.T) {
	for in, want := range map[string]string{
		`{"modid":"lower","ModID":"UPPER"}`: "UPPER",
		`{"ModID":"UPPER","modid":"lower"}`: "lower",
	} {
		for range 32 {
			info, err := Parse([]byte(in))
			if err != nil || info.ModID != want {
				t.Fatalf("%s: info = %+v, %v", in, info, err)
			}
		}
	}
}

func TestParseDuplicateGameDepCase(t *testing.T) {
	info, err := Parse([]byte(`{"dependencies":{"game":"1.20","Game":"1.21"}}`))
	if err != nil || !slices.Equal(info.Dependencies, []string{"game"}) || info.GameVersion != "1.21" {
		t.Fatalf("info = %+v, %v", info, err)
	}
	info, err = Parse([]byte(`{"dependencies":{"Game":"1.21","game":"1.20"}}`))
	if err != nil || info.GameVersion != "1.20" {
		t.Fatalf("info = %+v, %v", info, err)
	}
}

// A manifest with no modid, or a null one, gets the id the game derives from its name; a present modid, even empty,
// stays as it is.
func TestParseDerivesAMissingModIDFromTheName(t *testing.T) {
	for in, want := range map[string]string{
		`{"name": "Carry On!"}`:                "carryon",
		`{"name": "Carry On!", "modid": null}`: "carryon",
		`{"name": "Carry On!", "modid": ""}`:   "",
		`{"name": "3D Map"}`:                   "",
	} {
		info, err := Parse([]byte(in))
		if err != nil || info.ModID != want {
			t.Fatalf("%s: info = %+v, %v", in, info, err)
		}
	}
}
