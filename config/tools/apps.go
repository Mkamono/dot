package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/sys/unix"
)

var ids = map[string]string{"koe": "com.mkamono.Koe", "rayvy": "dev.rayvy.Rayvy", "remap": "com.local.remap", "pulse": "com.mkamono.Pulse", "menu-bar-shelf": "local.macos.MenuBarShelf.Standalone"}

func appNames() []string { return slices.Sorted(maps.Keys(ids)) }

type release struct{ Version, URL, SHA256, Artifact string }
type settings struct {
	Bootstrap struct{ Packages map[string]any }
}

func (r release) validate(name string) error {
	if filepath.Base(r.Artifact) != r.Artifact || !strings.HasSuffix(r.Artifact, ".app") ||
		!regexp.MustCompile("^[a-f0-9]{64}$").MatchString(r.SHA256) ||
		!regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`).MatchString(r.Version) ||
		!strings.HasPrefix(r.URL, "https://github.com/Mkamono/"+name+"/releases/download/v{{version}}/") {
		return fmt.Errorf("%s: invalid release settings", name)
	}
	return nil
}

func (cfg settings) release(name string) release {
	fields, _ := cfg.Bootstrap.Packages["macos-app:"+name].(map[string]any)
	value := func(k string) string { v, _ := fields[k].(string); return v }
	return release{value("version"), value("url"), value("sha256"), value("artifact")}
}

func update(names []string, install bool) error {
	var cfg settings
	releases := map[string]release{}
	if err := readTOML(filepath.Join(config, "config.macos.toml"), &cfg); err != nil {
		return err
	}
	args := []string{"-C", home, "bootstrap", "packages", "apply"}
	for _, name := range names {
		pkg := "macos-app:" + name
		releases[name] = cfg.release(name)
		if err := releases[name].validate(name); err != nil {
			return err
		}
		args = append(args, pkg)
	}
	// The upgrade swaps in an unsigned build. Anything launchd (or the quitting app) restarts from it dies with
	// OS_REASON_CODESIGNING and launchd then unloads the job, so remember what ran and take the job out first.
	running := map[string]bool{}
	for _, name := range names {
		running[name] = releases[name].isRunning(name)
		if install {
			_ = exec.Command("/bin/launchctl", "bootout", job(name)).Run()
		}
	}
	if install {
		mise := filepath.Join(home, ".local/bin/mise")
		if err := run(mise, args...); err != nil {
			return err
		}
		// apply installs only missing packages; upgrade moves installed ones to the pinned version.
		args[4] = "upgrade"
		if err := run(mise, args...); err != nil {
			return err
		}
	}
	key, err := identity()
	if err != nil {
		return err
	}
	var failed error
	for _, name := range names {
		swapped, err := releases[name].apply(name, key)
		if err != nil {
			failed = errors.Join(failed, fmt.Errorf("%s: %w", name, err))
		}
		// Bring back what ran before, even when signing failed (the job was unloaded above).
		if running[name] && (swapped || install) {
			if rerr := releases[name].relaunch(name); rerr != nil {
				failed = errors.Join(failed, fmt.Errorf("%s: restart: %w", name, rerr))
			}
		}
	}
	return failed
}

func (r release) unpack(name, tmp string) error {
	zip := filepath.Join(tmp, "release.zip")
	cached, _ := filepath.Glob(filepath.Join(home, "Library/Caches/mise/system-brew/casks", name+"-"+r.Version+"-*.zip"))
	for _, path := range cached {
		data, err := os.ReadFile(path)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != r.SHA256 {
			continue
		}
		if err := os.WriteFile(zip, data, 0600); err != nil {
			return err
		}
		return run("/usr/bin/ditto", "-xk", zip, tmp)
	}
	url := strings.ReplaceAll(r.URL, "{{version}}", r.Version)
	if err := run("/usr/bin/curl", "-fsSL", "--proto", "=https", "--retry", "2", url, "-o", zip); err != nil {
		return err
	}
	data, err := os.ReadFile(zip)
	if err != nil {
		return err
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != r.SHA256 {
		return errors.New("SHA-256 mismatch")
	}
	return run("/usr/bin/ditto", "-xk", zip, tmp)
}

func bundle(name, path string) (string, error) {
	err := filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("unexpected symlink: %s", p)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	field := func(k string) (string, error) {
		out, err := exec.Command("/usr/bin/plutil", "-extract", k, "raw", filepath.Join(path, "Contents/Info.plist")).Output()
		return strings.TrimSpace(string(out)), err
	}
	id, err := field("CFBundleIdentifier")
	if err != nil {
		return "", err
	}
	if id != ids[name] {
		return "", fmt.Errorf("%s: unexpected bundle ID %q", name, id)
	}
	return field("CFBundleExecutable")
}

func verify(name, path, key string) error {
	req := fmt.Sprintf(`identifier "%s" and certificate leaf = H"%s"`, ids[name], key)
	return exec.Command("/usr/bin/codesign", "--verify", "--strict", "-R="+req, path).Run()
}

func sign(name, path, key string) error {
	if err := run("/usr/bin/codesign", "-fs", key, "--timestamp=none", path); err != nil {
		return err
	}
	return verify(name, path, key)
}

func (r release) apply(name, key string) (bool, error) {
	app := filepath.Join("/Applications", r.Artifact)
	_, err := bundle(name, app)
	if err != nil {
		return false, err
	}
	if verify(name, app, key) == nil {
		fmt.Println(name, "already signed")
		return false, nil
	}
	tmp, err := os.MkdirTemp("/Applications", ".mise-sign-*")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(tmp)
	if err := r.unpack(name, tmp); err != nil {
		return false, err
	}
	staged := filepath.Join(tmp, r.Artifact)
	if _, err := bundle(name, staged); err != nil {
		return false, err
	}
	if err := run("/usr/bin/diff", "-qr", staged, app); err != nil {
		return false, err
	}
	if err := sign(name, staged, key); err != nil {
		return false, err
	}
	if err := unix.RenamexNp(staged, app, unix.RENAME_SWAP); err != nil {
		return false, err
	}
	fmt.Println(name, "signed")
	return true, nil
}

func job(name string) string { return fmt.Sprintf("gui/%d/dev.mise.%s", os.Getuid(), name) }

func agentPlist(name string) string {
	return filepath.Join(home, "Library/LaunchAgents", "dev.mise."+name+".plist")
}

// isRunning reports whether the installed app's executable has a live process.
func (r release) isRunning(name string) bool {
	app := filepath.Join("/Applications", r.Artifact)
	exe, err := bundle(name, app)
	if err != nil {
		return false
	}
	return exec.Command("/usr/bin/pgrep", "-fx", regexp.QuoteMeta(filepath.Join(app, "Contents/MacOS", exe))+"( .*)?").Run() == nil
}

// relaunch starts the signed app. launchd pins a job to the cdhash it was loaded with, so an app with a login
// agent is loaded again from its plist; one without is opened directly.
func (r release) relaunch(name string) error {
	if _, err := os.Stat(agentPlist(name)); err == nil {
		_ = exec.Command("/bin/launchctl", "bootout", job(name)).Run()
		return run("/bin/launchctl", "bootstrap", fmt.Sprintf("gui/%d", os.Getuid()), agentPlist(name))
	}
	return run("/usr/bin/open", "-n", filepath.Join("/Applications", r.Artifact))
}
