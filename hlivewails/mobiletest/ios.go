package mobiletest

import (
	"cmp"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// simulator is an iOS Simulator, controlled by the simctl command that comes with Xcode.
type simulator struct {
	id    string
	appID string
}

func newSimulator(appID string) *simulator {
	return &simulator{id: cmp.Or(os.Getenv("MOBILETEST_DEVICE"), "booted"), appID: appID}
}

func (s *simulator) simctl(args ...string) ([]byte, error) {
	return run("xcrun", append([]string{"simctl"}, args...)...)
}

func (s *simulator) launch() error {
	_, err := s.simctl("launch", s.id, s.appID)

	return err
}

func (s *simulator) stop() error {
	// It's an error if it isn't running
	_, _ = s.simctl("terminate", s.id, s.appID)

	return nil
}

// clear deletes the files in the folder that Wails gives as its storage path.
func (s *simulator) clear() error {
	out, err := s.simctl("get_app_container", s.id, s.appID, "data")
	if err != nil {
		return err
	}

	files, err := filepath.Glob(filepath.Join(strings.TrimSpace(string(out)), "Library", "Application Support", "*"))
	if err != nil {
		return fmt.Errorf("mobiletest: clear: %w", err)
	}

	for _, file := range files {
		if err := os.RemoveAll(file); err != nil {
			return fmt.Errorf("mobiletest: clear: %w", err)
		}
	}

	return nil
}

// A simulator uses this computer's network.
func (s *simulator) control() (string, error) { return "127.0.0.1:" + controlPort, nil }

func (s *simulator) setDark(dark bool) error {
	appearance := "light"
	if dark {
		appearance = "dark"
	}

	_, err := s.simctl("ui", s.id, "appearance", appearance)

	return err
}

func (s *simulator) screenshot() ([]byte, error) {
	// It can't write to its output, only to a file
	folder, err := os.MkdirTemp("", "mobiletest")
	if err != nil {
		return nil, fmt.Errorf("mobiletest: screenshot: %w", err)
	}

	defer func() { _ = os.RemoveAll(folder) }()

	path := filepath.Join(folder, "screen.png")
	if _, err := s.simctl("io", s.id, "screenshot", "--type=png", path); err != nil {
		return nil, err
	}

	picture, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("mobiletest: screenshot: %w", err)
	}

	return picture, nil
}

func (s *simulator) record(path string) (func() error, error) {
	// It lasts until it's interrupted, so there's no context to end it
	//nolint:gosec,noctx
	cmd := exec.Command("xcrun", "simctl", "io", s.id, "recordVideo", "--codec=h264", "--force", path)

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("mobiletest: record: %w", err)
	}

	// The time it takes to start
	time.Sleep(time.Second)

	return func() error {
		if err := cmd.Process.Signal(os.Interrupt); err != nil {
			return fmt.Errorf("mobiletest: record: %w", err)
		}

		if err := cmd.Wait(); err != nil {
			return fmt.Errorf("mobiletest: record: %w", err)
		}

		return nil
	}, nil
}
