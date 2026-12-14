package main

import (
	"encoding/json"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

// The installed schema supplies field names. Never recurse into arbitrary
// dictionaries, which may be keyed by a URL, extension ID or session ID.
func captureSettings(out object, path string, values, schema object) {
	for key, value := range values {
		def, ok := schema[key].(object)
		if !ok {
			continue
		}
		p := path + "." + key
		if strings.HasPrefix(p, "biscuit.") && !strings.HasPrefix(key, "auto_hide_") {
			continue
		}
		switch p {
		case "address_bar.show_search_suggestions_warning", "address_bar.show_blocker_warning", "tabs.button", "theme.is_dark", "theme.is_dark_private", "panels.state", "panels.web":
			continue
		case "address_bar.autocomplete.tld", "address_bar.autocomplete.suffix_expansion.value":
			if s, ok := value.(string); ok && safeLabel(s) && !strings.Contains(s, ":") {
				out[p] = s
			}
			continue
		case "tabs.new_page.custom_url":
			if s, ok := value.(string); ok && safeURL(s) {
				out[p] = s
			}
			continue
		case "themes.user", "theme.schedule.timeline":
			if items := themeItems(value, p == "themes.user"); len(items) > 0 {
				out[p] = items
			}
			continue
		case "panels.window_defaults", "theme.schedule.o_s":
			dict, _ := value.(object)
			fields, _ := def["default"].(object)
			for k := range fields {
				if val, ok := scalar(dict[k]); ok {
					out[p+"."+k] = val
				}
			}
			continue
		}
		if def["type"] == nil {
			child, _ := value.(object)
			captureSettings(out, p, child, def)
			continue
		}
		switch def["type"] {
		case "boolean", "integer", "enum", "double":
			if val, ok := scalar(value); ok {
				out[p] = val
			}
		case "string":
			if path == "theme" || path == "themes" {
				if s, ok := value.(string); ok && themeID.MatchString(s) {
					out[p] = s
				}
			}
		}
	}
}

func scalar(value any) (any, bool) {
	switch x := value.(type) {
	case bool:
		return x, true
	case json.Number:
		if n, err := x.Int64(); err == nil {
			return n, true
		}
		f, err := x.Float64()
		return f, err == nil
	case string:
		return x, themeID.MatchString(x)
	}
	return nil, false
}

var color = regexp.MustCompile(`^#[0-9a-fA-F]{3,8}$`)

func themeItems(value any, user bool) []object {
	items, _ := value.([]any)
	var result []object
	for _, item := range items {
		src, _ := item.(object)
		idKey := "themeId"
		fields := "id minutes hours undeletable"
		if user {
			idKey = "id"
			fields = "engineVersion version accentFromPage accentOnWindow accentSaturationLimit alpha blur contrast preferSystemAccent radius transparencyTabBar transparencyTabs"
		}
		id, _ := src[idKey].(string)
		if !themeID.MatchString(id) {
			continue
		}
		dst := object{idKey: id}
		for _, k := range strings.Fields(fields) {
			if x, ok := scalar(src[k]); ok {
				dst[k] = x
			}
		}
		if user {
			if name, ok := src["name"].(string); ok && safeLabel(name) {
				dst["name"] = name
			}
			for _, k := range strings.Fields("colorAccentBg colorBg colorFg colorHighlightBg colorWindowBg") {
				if s, ok := src[k].(string); ok && color.MatchString(s) {
					dst[k] = s
				}
			}
		}
		result = append(result, dst)
	}
	return result
}

// Drop the whole rule instead of stripping a sensitive suffix and changing
// which sites match. Credentials can occur in path segments as well as queries.
var sensitive = regexp.MustCompile(`(?i)(?:password|passwd|secret|token|api[-_]?key|authorization|bearer|session|signature|(?:^|[/.])hooks?\.|webhook|private[-_ ]?key|github_pat_|gh[pousr]_|xox[baprs]-|\bsk-|AKIA[A-Z0-9]{16}|[a-z0-9_-]{28,}|(?:^|/)(?:auth|login|invite|reset|oauth|callback|key|hooks|join|code)(?:/|$))`)

func safeLabel(s string) bool {
	return len(s) <= 256 && !strings.ContainsAny(s, "@=\\?#%") && !strings.HasPrefix(s, "/") && !strings.HasPrefix(s, "~/") && !strings.Contains(s, "://") && !strings.ContainsFunc(s, unicode.IsControl) && !sensitive.MatchString(s)
}

func safeURL(s string) bool {
	if strings.ContainsAny(s, "?#@%\\=;") || strings.ContainsFunc(s, unicode.IsSpace) || sensitive.MatchString(s) {
		return false
	}
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil
}

func (r route) safe() bool {
	switch r.Type {
	case "STARTSWITH", "EQUALS", "CONTAINS":
	default:
		return false
	}
	s := r.Expression
	if strings.Contains(s, "://") {
		return safeURL(s)
	}
	if s == "" || strings.ContainsAny(s, ":?#@%\\=;") || strings.ContainsFunc(s, unicode.IsSpace) || sensitive.MatchString(s) {
		return false
	}
	return !strings.ContainsFunc(s, unicode.IsControl) && !strings.HasPrefix(s, "//") && !strings.HasPrefix(s, "/Users/") && !strings.HasPrefix(s, "/private/") && !strings.HasPrefix(s, "~/")
}
