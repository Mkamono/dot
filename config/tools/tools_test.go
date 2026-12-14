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
	base, err := filepath.Abs("../vivaldi")
	if err != nil {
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
	if err := shortcuts(v, map[string]string{"COMMAND_WORKSPACE_SWITCH_1": "ctrl+1"}); err == nil {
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
