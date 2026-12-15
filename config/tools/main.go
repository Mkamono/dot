// Local macOS tasks. Run from this module via mise.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

var home = os.Getenv("HOME")
var config = filepath.Join(home, ".config/mise")

func main() {
	if err := dispatch(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func dispatch(args []string) error {
	if len(args) == 0 {
		return errors.New("expected a task")
	}
	switch args[0] {
	case "snapshot":
		return snapshot(filepath.Join(home, "Library/Application Support/Vivaldi"), filepath.Join(config, "vivaldi"))
	case "vivaldi":
		return applyVivaldi(filepath.Join(home, "Library/Application Support/Vivaldi"), filepath.Join(config, "vivaldi"))
	case "sign":
		if len(args) != 3 || ids[args[1]] == "" {
			return errors.New("app:sign <name> <path.app>")
		}
		path := args[2]
		if !filepath.IsAbs(path) {
			path = filepath.Join(os.Getenv("MISE_ORIGINAL_CWD"), path)
		}
		if _, err := bundle(args[1], path); err != nil {
			return err
		}
		key, err := identity()
		if err != nil {
			return err
		}
		return sign(args[1], path, key)
	case "update":
		if len(args) != 2 || ids[args[1]] == "" {
			return errors.New("app:update <rayvy|remap|pulse|menu-bar-shelf|koe>")
		}
		return update(args[1:], true)
	case "update-all", "post-packages":
		if len(args) != 1 {
			return errors.New("unexpected argument")
		}
		return update(appNames(), args[0] == "update-all")
	}
	return fmt.Errorf("unknown task %q", args[0])
}

func readTOML(path string, value any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return toml.Unmarshal(data, value)
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// Write in the destination directory so rename is atomic.
func replace(path string, data []byte, check func() error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".mise-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if check != nil {
		if err := check(); err != nil {
			return err
		}
	}
	return os.Rename(f.Name(), path)
}
