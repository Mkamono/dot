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
	for _, name := range names {
		if err := releases[name].apply(name, key); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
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

func (r release) apply(name, key string) error {
	app := filepath.Join("/Applications", r.Artifact)
	exe, err := bundle(name, app)
	if err != nil {
		return err
	}
	if verify(name, app, key) == nil {
		fmt.Println(name, "already signed")
		return nil
	}
	tmp, err := os.MkdirTemp("/Applications", ".mise-sign-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := r.unpack(name, tmp); err != nil {
		return err
	}
	staged := filepath.Join(tmp, r.Artifact)
	if _, err := bundle(name, staged); err != nil {
		return err
	}
	if err := run("/usr/bin/diff", "-qr", staged, app); err != nil {
		return err
	}
	if err := sign(name, staged, key); err != nil {
		return err
	}
	if err := unix.RenamexNp(staged, app, unix.RENAME_SWAP); err != nil {
		return err
	}
	fmt.Println(name, "signed")
	return restart(name, app, exe)
}

func restart(name, app, executable string) error {
	exe := filepath.Join(app, "Contents/MacOS", executable)
	job := fmt.Sprintf("gui/%d/dev.mise.%s", os.Getuid(), name)
	info, agentErr := exec.Command("/bin/launchctl", "print", job).Output()
	pids, err := exec.Command("/usr/bin/pgrep", "-fx", regexp.QuoteMeta(exe)+"( .*)?").Output()
	if err != nil {
		var status *exec.ExitError
		if !errors.As(err, &status) || status.ExitCode() != 1 {
			return err
		}
		// Not running: the package upgrade quits the old app, so an app with a login agent is started again.
		if agentErr == nil {
			return run("/bin/launchctl", "kickstart", job)
		}
		return nil
	}
	managed := regexp.MustCompile(`(?m)^\s*pid = (\d+)$`).FindStringSubmatch(string(info))
	for _, pid := range strings.Fields(string(pids)) {
		if len(managed) == 0 || pid != managed[1] {
			if err := run("/bin/kill", "-TERM", pid); err != nil {
				return err
			}
		}
	}
	if agentErr == nil {
		return run("/bin/launchctl", "kickstart", "-k", job)
	}
	return run("/usr/bin/open", "-n", app)
}
