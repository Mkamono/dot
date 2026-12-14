package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestProfile(t *testing.T) {
	root := t.TempDir()
	base := t.TempDir()
	const fixture = `
[shortcuts]
COMMAND_PAGE_COPY_URL=["shift+meta+c"]
COMMAND_WORKSPACE_SWITCH_1=["ctrl+1"]
COMMAND_WORKSPACE_SWITCH_2=["ctrl+2"]
COMMAND_WORKSPACE_SWITCH_3=["ctrl+3"]
[[workspace]]
id=913001
name="Example"
`
	if err := os.WriteFile(filepath.Join(base, "config.toml"), []byte(fixture), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "Default/Preferences")
	data := []byte(`{"n":9007199254740993,"vivaldi":{"actions":[{"COMMAND_WORKSPACE_SWITCH_1":{},"COMMAND_WORKSPACE_SWITCH_2":{},"COMMAND_WORKSPACE_SWITCH_3":{}}],"workspaces":{"list":[{"id":913001,"keep":true},{"id":42,"name":"manual"}],"link_routes":[{"id":"manual","expression":"https://example.org/"}]}}}`)
	if err := replace(path, data, nil); err != nil {
		t.Fatal(err)
	}
	if err := applyVivaldi(root, base); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"9007199254740993", `"keep":true`, `"name":"manual"`, `"id":"manual"`, `"ctrl+1"`, `"ctrl+2"`, `"ctrl+3"`, `"COMMAND_PAGE_COPY_URL":{"shortcuts":["shift+meta+c"]}`} {
		if !bytes.Contains(first, []byte(want)) {
			t.Errorf("missing %s", want)
		}
	}
	if err := applyVivaldi(root, base); err != nil {
		t.Fatal(err)
	}
	again, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(first, again) {
		t.Fatal("not idempotent")
	}
	if err := os.Symlink("absent", filepath.Join(root, "SingletonLock")); err != nil {
		t.Fatal(err)
	}
	if err := applyVivaldi(root, base); err == nil {
		t.Fatal("ignored lock")
	}
}

func TestConflict(t *testing.T) {
	v := object{}
	json.Unmarshal([]byte(`{"actions":[{"COMMAND_WORKSPACE_SWITCH_1":{},"OTHER":{"shortcuts":["ctrl+1"]}}]}`), &v)
	if err := shortcuts(v, map[string][]string{"COMMAND_WORKSPACE_SWITCH_1": {"ctrl+1"}}); err == nil {
		t.Fatal("shortcut collision")
	}
}

func TestPinnedReleases(t *testing.T) {
	var cfg settings
	if err := readTOML("../config.macos.toml", &cfg); err != nil {
		t.Fatal(err)
	}
	for name := range ids {
		r := cfg.release(name)
		if err := r.validate(name); err != nil {
			t.Fatal(err)
		}
		r.Artifact = "../outside.app"
		if r.validate(name) == nil {
			t.Fatal("unsafe artifact")
		}
	}
}

func TestSwapGuard(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := replace(path, []byte("original"), nil); err != nil {
		t.Fatal(err)
	}
	if err := replace(path, []byte("changed"), func() error { return os.ErrExist }); err == nil {
		t.Fatal("expected conflict")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "original" {
		t.Fatal("overwrote file")
	}
}

func TestPublicSnapshot(t *testing.T) {
	raw := []byte(`{"vivaldi":{"tabs":{"bar":{"width":250}},"secret":"private","theme":{"schedule":{"o_s":{"light":"private"}}},"actions":[{"COMMAND_COPY":{"shortcuts":["meta+c"]},"COMMAND_CLEAR":{"shortcuts":[]},"COMMAND_NEW":{"shortcuts":["shift+meta+c"]},"COMMAND_UNSAFE":{"shortcuts":["private"]},"private":{"shortcuts":["ctrl+1"]}}],"workspaces":{"list":[{"id":2,"name":"旅行","emoji":"🚃"},{"id":1,"name":"secret=private"}],"link_routes":[{"workspaceId":1,"type":"STARTSWITH","expression":"https://example.org/"},{"workspaceId":1,"type":"STARTSWITH","expression":"https://example.org/?token=private"}]}}}`)
	defaults := object{"COMMAND_COPY": object{"shortcuts": []any{"meta+c"}}, "COMMAND_CLEAR": object{"shortcuts": []any{"ctrl+d"}}}
	schema := object{"tabs": object{"bar": object{"width": object{"type": "integer"}}}}
	spec, err := extract(raw, schema, defaults)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(spec)
	if bytes.Contains(data, []byte("private")) || len(spec.Preferences) != 1 || len(spec.Workspaces) != 2 || spec.Workspaces[0].Name != "旅行" || spec.Workspaces[0].Emoji != "🚃" || len(spec.Routes) != 1 || len(spec.Shortcuts) != 2 || spec.Shortcuts["COMMAND_CLEAR"] == nil || spec.Shortcuts["COMMAND_NEW"][0] != "shift+meta+c" {
		t.Fatalf("unexpected snapshot %s", data)
	}
	for _, bad := range []string{"{", "{}", "null", `{"vivaldi":{"actions":[{}]}}`} {
		if _, err := extract([]byte(bad), schema, defaults); err == nil {
			t.Fatal("accepted incomplete profile")
		}
	}
}

func TestSnapshotRoundTrip(t *testing.T) {
	paths, _ := filepath.Glob("/Applications/Vivaldi.app")
	if len(paths) == 0 {
		t.Skip("Vivaldi not installed")
	}
	base, root := t.TempDir(), t.TempDir()
	file := "config.toml"
	data, err := os.ReadFile(filepath.Join("../vivaldi", file))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, file), data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := applyVivaldi(root, base); err != nil {
		t.Fatal(err)
	}
	if err := snapshot(root, base); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(base, "config.toml")
	before, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	if err := applyVivaldi(other, base); err != nil {
		t.Fatal(err)
	}
	if err := snapshot(other, base); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "Default/Preferences"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := snapshot(other, base); err == nil {
		t.Fatal("accepted corrupt profile")
	}
	after, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("unstable snapshot")
	}
}

func TestRulePublication(t *testing.T) {
	for _, s := range []string{"https://a:b@example.org/", "https://example.org/#private", "https://example.org/?code=abc", "https://example.org/%74oken/x", "https://example.org/invite/abc", "https://example.org/0123456789abcdef0123456789abcdef", "file:///Users/test", "/Users/me", "https://hooks.slack.com/services/foo", "token=abc", "https://example.org/auth/a"} {
		if (route{Type: "CONTAINS", Expression: s}).safe() {
			t.Errorf("unsafe rule accepted %q", s)
		}
	}
	for _, s := range []string{"https://app.example.org/", "http://localhost:8080/path", "example.com", "/docs/", "仕事"} {
		if !(route{Type: "CONTAINS", Expression: s}).safe() {
			t.Errorf("safe rule rejected %q", s)
		}
	}
}

func TestRuleOrder(t *testing.T) {
	spec := preferences{Workspaces: []workspace{{ID: 2}, {ID: 1}}, Routes: []route{{1, "EQUALS", "https://example.org/a"}, {2, "STARTSWITH", "https://example.org/"}, {1, "CONTAINS", "example.org"}}}
	ws := object{}
	for range 2 {
		if err := workspaces(ws, spec); err != nil {
			t.Fatal(err)
		}
		rules := ws["link_routes"].([]any)
		if len(rules) != 3 {
			t.Fatal("duplicate rules")
		}
		for i, r := range spec.Routes {
			if rules[i].(object)["type"] != r.Type {
				t.Fatal("rule priority changed")
			}
		}
	}
}

func TestSettingsScope(t *testing.T) {
	out := object{}
	schema := object{"visible": object{"type": "boolean"}, "typed_history": object{"type": "list"}, "path": object{"type": "file_path"}}
	captureSettings(out, "address_bar", object{"visible": false, "typed_history": []any{"private"}, "path": "/Users/private", "private": true}, schema)
	if len(out) != 1 || out["address_bar.visible"] != false {
		t.Fatal("schema scope")
	}
	themes := themeItems([]any{object{"id": "Vivaldi1", "name": "Blue", "colorBg": "#ffffff", "backgroundImage": "/Users/private", "url": "private"}}, true)
	if len(themes) != 1 || len(themes[0]) != 3 || themes[0]["colorBg"] != "#ffffff" {
		t.Fatal("theme scope")
	}
}

func TestThemeRestore(t *testing.T) {
	base := t.TempDir()
	root := t.TempDir()
	path := filepath.Join(root, "Default/Preferences")
	if err := replace(path, []byte(`{"vivaldi":{"themes":{"user":[{"id":"Vivaldi1","backgroundImage":"local"},{"id":"Vivaldi2"}]}}}`), nil); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "config.toml"), []byte(`[[preferences.'themes.user']]
id="Vivaldi1"
colorBg="#abcdef"
`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := applyVivaldi(root, base); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	for _, want := range []string{"local", "Vivaldi2", "#abcdef"} {
		if !bytes.Contains(data, []byte(want)) {
			t.Fatal("lost theme settings")
		}
	}
}
