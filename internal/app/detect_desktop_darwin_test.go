package app

import "testing"

func TestDesktopRunningWithLeftoverHelpers(t *testing.T) {
	cfg := DefaultNormal()
	const bundle = "/Applications/Antigravity.app/Contents/"
	for _, tc := range []struct {
		name, path string
		want       bool
	}{
		{"Antigravity", bundle + "MacOS/Antigravity", true},
		{"Antigravity Helper", bundle + "Frameworks/Antigravity Helper.app/Contents/MacOS/Antigravity Helper", false},
		{"language_server", bundle + "Resources/bin/language_server", false},
		{"Antigravity", "", true},
		{"Antigravity Helper", "", false},
	} {
		if got := IsProcessMatch(tc.name, tc.path, cfg); got != tc.want {
			t.Errorf("IsProcessMatch(%q, %q) = %v, want %v", tc.name, tc.path, got, tc.want)
		}
	}
}
