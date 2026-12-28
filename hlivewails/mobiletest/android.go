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

// emulator is an Android Emulator, controlled by the adb command that comes with the Android SDK.
type emulator struct {
	path   string
	serial string
	appID  string
}

func newEmulator(appID string) (*emulator, error) {
	e := &emulator{path: findADB(), serial: os.Getenv("MOBILETEST_DEVICE"), appID: appID}

	if e.serial != "" {
		return e, nil
	}

	out, err := run(e.path, "devices")
	if err != nil {
		return nil, err
	}

	var found []string

	for line := range strings.Lines(string(out)) {
		if serial, state, _ := strings.Cut(strings.TrimSpace(line), "\t"); state == "device" {
			found = append(found, serial)
		}
	}

	if len(found) != 1 {
		return nil, fmt.Errorf("mobiletest: %w, found %q", errDevice, found)
	}

	e.serial = found[0]

	return e, nil
}

// findADB looks in the PATH, and then where the Android SDK is by default.
func findADB() string {
	if path, err := exec.LookPath("adb"); err == nil {
		return path
	}

	home, _ := os.UserHomeDir()
	sdk := cmp.Or(os.Getenv("ANDROID_HOME"), os.Getenv("ANDROID_SDK_ROOT"), filepath.Join(home, "Library", "Android", "sdk"))

	return filepath.Join(sdk, "platform-tools", "adb")
}

func (e *emulator) adb(args ...string) ([]byte, error) {
	return run(e.path, append([]string{"-s", e.serial}, args...)...)
}

// input runs Android's input command, which touches the screen and presses keys.
func (e *emulator) input(args ...string) error {
	command := []string{"shell", "input"}

	// They're read by the phone's shell
	for _, arg := range args {
		command = append(command, "'"+strings.ReplaceAll(arg, "'", `'\''`)+"'")
	}

	_, err := e.adb(command...)

	return err
}

func (e *emulator) launch() error {
	// The activity has the same name in every Wails app
	_, err := e.adb("shell", "am", "start", "-W", "-n", e.appID+"/com.wails.app.MainActivity")

	return err
}

func (e *emulator) stop() error {
	_, err := e.adb("shell", "am", "force-stop", e.appID)

	return err
}

func (e *emulator) clear() error {
	_, err := e.adb("shell", "pm", "clear", e.appID)

	return err
}

// control makes a port on this computer lead to the one on the phone.
func (e *emulator) control() (string, error) {
	const local = "18717"

	if _, err := e.adb("wait-for-device", "forward", "tcp:"+local, "tcp:"+controlPort); err != nil {
		return "", err
	}

	return "127.0.0.1:" + local, nil
}

func (e *emulator) setDark(dark bool) error {
	night := "no"
	if dark {
		night = "yes"
	}

	_, err := e.adb("shell", "cmd", "uimode", "night", night)

	return err
}

func (e *emulator) screenshot() ([]byte, error) {
	return e.adb("exec-out", "screencap", "-p")
}

func (e *emulator) record(path string) (func() error, error) {
	const file = "/sdcard/mobiletest.mp4"

	// It runs on the phone by itself. Otherwise, the video would end when adb loses its connection, which it does at times.
	if _, err := e.adb("shell", "nohup screenrecord "+file+" </dev/null >/dev/null 2>&1 &"); err != nil {
		return nil, err
	}

	// The time it takes to start
	time.Sleep(time.Second)

	return func() error {
		// There's nothing to interrupt if it has already stopped, because of its time limit
		const stop = "pkill -INT screenrecord; while pgrep screenrecord >/dev/null; do sleep 0.1; done"
		if _, err := e.adb("wait-for-device", "shell", stop); err != nil {
			return err
		}

		if _, err := e.adb("pull", file, path); err != nil {
			return err
		}

		_, err := e.adb("shell", "rm", file)

		return err
	}, nil
}
