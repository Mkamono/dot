package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

type object = map[string]any
type workspace struct {
	ID       int64    `toml:"id"`
	Name     string   `toml:"name"`
	Emoji    string   `toml:"emoji"`
	Prefixes []string `toml:"prefixes"`
}
type preferences struct {
	Preferences object              `toml:"preferences"`
	Shortcuts   map[string][]string `toml:"shortcuts"`
	Workspaces  []workspace         `toml:"workspace"`
}

func readProfile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	return data, err
}

func unlocked(root string) error {
	_, err := os.Lstat(filepath.Join(root, "SingletonLock"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return errors.New("Vivaldi を ⌘Q で終了してから再実行してください。")
}

func applyVivaldi(root, base string) error {
	if err := unlocked(root); err != nil {
		return err
	}
	var spec preferences
	if err := readTOML(filepath.Join(base, "config.toml"), &spec); err != nil {
		return err
	}
	path := filepath.Join(root, "Default/Preferences")
	old, err := readProfile(path)
	if err != nil {
		return err
	}
	data := object{}
	if len(old) > 0 {
		// Chromium preferences can contain integers larger than 2^53.
		decoder := json.NewDecoder(bytes.NewReader(old))
		decoder.UseNumber()
		if !json.Valid(old) || decoder.Decode(&data) != nil || data == nil {
			return errors.New("invalid Vivaldi Preferences")
		}
	}
	before, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if err := merge(data, spec, filepath.Join(base, "css")); err != nil {
		return err
	}
	after, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if bytes.Equal(before, after) {
		fmt.Println("Vivaldi 設定は適用済みです。")
		return nil
	}
	err = replace(path, after, func() error {
		current, err := readProfile(path)
		if err != nil {
			return err
		}
		if !bytes.Equal(current, old) || (current == nil) != (old == nil) {
			return errors.New("Vivaldi の設定が変更されたため中止しました。")
		}
		return unlocked(root)
	})
	if err == nil {
		fmt.Println("Vivaldi 設定を適用しました。")
	}
	return err
}

func child(m object, key string) (object, error) {
	if _, ok := m[key]; !ok {
		m[key] = object{}
	}
	v, ok := m[key].(object)
	if !ok {
		return nil, fmt.Errorf("%s: expected object", key)
	}
	return v, nil
}

func merge(data object, spec preferences, css string) error {
	v, err := child(data, "vivaldi")
	if err != nil {
		return err
	}
	if err := shortcuts(v, spec.Shortcuts); err != nil {
		return err
	}
	for key, value := range spec.Preferences {
		parts := strings.Split(key, ".")
		target := v
		for _, part := range parts[:len(parts)-1] {
			target, err = child(target, part)
			if err != nil {
				return err
			}
		}
		target[parts[len(parts)-1]] = value
	}
	appearance, err := child(v, "appearance")
	if err != nil {
		return err
	}
	appearance["css_ui_mods_directory"] = css
	ws, err := child(v, "workspaces")
	if err != nil {
		return err
	}
	return workspaces(ws, spec)
}

func defaultActions() ([]any, error) {
	paths, err := filepath.Glob("/Applications/Vivaldi.app/Contents/Frameworks/*/Versions/Current/Resources/vivaldi/prefs_definitions.json")
	if err != nil || len(paths) == 0 {
		return nil, errors.New("Vivaldi shortcut defaults not found")
	}
	raw, err := os.ReadFile(paths[0])
	if err != nil {
		return nil, err
	}
	var schema struct {
		Vivaldi struct {
			Actions struct {
				Defaults []any `json:"default_mac"`
			}
		}
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		return nil, err
	}

	actions := schema.Vivaldi.Actions.Defaults
	if len(actions) == 0 {
		return nil, errors.New("missing default_mac")
	}
	if _, ok := actions[0].(object); !ok {
		return nil, errors.New("invalid default_mac")
	}
	return actions, nil
}

func keysFor(value any) ([]string, error) {
	cmd, ok := value.(object)
	if !ok {
		return nil, errors.New("invalid Vivaldi command")
	}
	keys, ok := cmd["shortcuts"].([]any)
	if !ok && cmd["shortcuts"] != nil {
		return nil, errors.New("invalid shortcuts")
	}
	result := []string{}
	for _, k := range keys {
		key, ok := k.(string)
		if !ok {
			return nil, errors.New("invalid shortcut")
		}
		result = append(result, key)
	}
	return result, nil
}

func shortcuts(v object, bindings map[string][]string) error {
	if len(bindings) == 0 {
		return nil
	}
	actions, ok := v["actions"].([]any)
	if !ok && v["actions"] != nil {
		return errors.New("invalid Vivaldi actions")
	}
	if len(actions) == 0 {
		var err error
		actions, err = defaultActions()
		if err != nil {
			return err
		}
		v["actions"] = actions
	}
	commands, ok := actions[0].(object)
	if !ok {
		return errors.New("invalid command map")
	}
	// Check the final assignments so key swaps and removals work together.
	owners := map[string]string{}
	for name, value := range commands {
		if _, changed := bindings[name]; changed {
			continue
		}
		keys, err := keysFor(value)
		if err != nil {
			return err
		}
		for _, key := range keys {
			owners[key] = name
		}
	}
	for name, keys := range bindings {
		target, err := child(commands, name)
		if err != nil {
			return err
		}
		out := []any{}
		for _, key := range keys {
			if other, used := owners[key]; used {
				return fmt.Errorf("%s is already assigned to %s", key, other)
			}
			owners[key] = name
			out = append(out, key)
		}
		target["shortcuts"] = out
	}
	return nil
}

func routeID(prefix string) string { return uuid.NewSHA1(uuid.NameSpaceURL, []byte(prefix)).String() }

func workspaces(ws object, spec preferences) error {
	list, routes := []any{}, []any{}
	existing := map[string]object{}
	spaces, ok := ws["list"].([]any)
	if !ok && ws["list"] != nil {
		return errors.New("invalid workspace list")
	}
	for _, value := range spaces {
		space, ok := value.(object)
		if !ok || space["id"] == nil {
			return errors.New("invalid workspace")
		}
		existing[fmt.Sprint(space["id"])] = space
	}
	managed := map[string]bool{}
	for _, entry := range spec.Workspaces {
		id := fmt.Sprint(entry.ID)
		if managed[id] {
			return fmt.Errorf("duplicate workspace %s", id)
		}
		managed[id] = true
		space := existing[id]
		if space == nil {
			space = object{}
		}
		space["id"], space["name"], space["emoji"] = entry.ID, entry.Name, entry.Emoji
		list = append(list, space)
		for _, prefix := range entry.Prefixes {
			u, err := url.Parse(prefix)
			if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || !strings.HasPrefix(u.Path, "/") {
				return fmt.Errorf("invalid HTTPS prefix %q", prefix)
			}
			for _, prev := range routes {
				if strings.HasPrefix(prefix, prev.(object)["expression"].(string)) {
					return fmt.Errorf("overlapping route %q", prefix)
				}
			}
			routes = append(routes, object{"id": routeID(prefix), "type": "STARTSWITH", "expression": prefix, "workspaceId": entry.ID})
		}
	}
	// Preserve user-created spaces and routes. Only replace our UUIDv5 rules.
	for _, space := range spaces {
		if !managed[fmt.Sprint(space.(object)["id"])] {
			list = append(list, space)
		}
	}
	old, ok := ws["link_routes"].([]any)
	if !ok && ws["link_routes"] != nil {
		return errors.New("invalid workspace rules")
	}
	for _, value := range old {
		rule, ok := value.(object)
		if !ok {
			return errors.New("invalid workspace rule")
		}
		prefix, _ := rule["expression"].(string)
		if rule["id"] != routeID(prefix) {
			routes = append(routes, rule)
		}
	}
	ws["list"], ws["link_routes"] = list, routes
	return nil
}
