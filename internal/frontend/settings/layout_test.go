package settings

import (
	"testing"

	"musica-nativa/internal/domain/themes/catalog"
	"musica-nativa/internal/frontend/ui"
)

func TestNativeSettingsSectionsPreserveActions(t *testing.T) {
	u := &ui.State{}
	u.Library.Themes = catalog.BuiltIn()
	u.Library.ActiveTheme = ui.AuroraDesktopThemeID
	u.Library.OutputDevices = []ui.AudioDevice{{ID: "one", Name: "Headphones"}}
	sections := nativeSettingsSections(u, ui.PlaybackState{OutputMode: "exclusive", DeviceID: "one"})
	if len(sections) != 6 {
		t.Fatalf("sections %d", len(sections))
	}
	seen := map[string]nativeSettingEntry{}
	for _, section := range sections {
		for _, row := range section.entries {
			if _, exists := seen[row.id]; exists || row.action == nil {
				t.Fatalf("invalid row %s", row.id)
			}
			seen[row.id] = row
		}
	}
	for _, id := range []string{"native-update", "theme-edit", "library-folders", "library-refresh", "lyrics", "diagnostics", "shortcuts", "eq", "mode:shared", "mode:exclusive", "default-output", "device:one"} {
		if _, ok := seen[id]; !ok {
			t.Fatalf("action lost %s", id)
		}
	}
	if !seen["mode:exclusive"].selected || !seen["device:one"].selected || seen["mode:shared"].selected || seen["default-output"].selected {
		t.Fatal("incorrect audio selection")
	}
}
