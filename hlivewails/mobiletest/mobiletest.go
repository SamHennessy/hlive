package mobiletest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Timeout is how long to wait for anything.
var Timeout = 10 * time.Second

// controlPort is where hlivewails listens, see control_uitest.go.
const controlPort = "8717"

// startTimeouts is how many timeouts an app gets to start in.
const startTimeouts = 4

var (
	errAnswer  = errors.New("the app didn't answer")
	errNoBack  = errors.New("iOS has no back button")
	errDevice  = errors.New("needs one running device, start one or name it with MOBILETEST_DEVICE")
	errGaveUp  = errors.New("gave up waiting")
	errPicture = errors.New("the picture isn't a PNG")
)

// Platform is the kind of phone.
type Platform string

const (
	IOS     Platform = "ios"
	Android Platform = "android"
)

// device is what's different about each platform.
type device interface {
	launch() error
	stop() error
	clear() error
	// control returns the address of the app's control server, on this computer
	control() (string, error)
	setDark(dark bool) error
	screenshot() ([]byte, error)
	// record returns a function that finishes the video
	record(path string) (func() error, error)
}

// Phone is a simulator, or an emulator, that's running an app.
type Phone struct {
	// Pause is how long to wait after each step. Set it when recording, so there's time to see what each one did.
	Pause time.Duration

	platform Platform
	device   device
	url      string
	// Where to save a picture after each step, while recording
	steps string
	step  int
}

// Attach starts an app that's installed on the running simulator or emulator, and waits for HLive to connect. The ID is the
// iOS bundle identifier, or the Android application ID. MOBILETEST_DEVICE picks a device, by its UDID or serial number, if
// more than one is running.
func Attach(platform Platform, appID string) (*Phone, error) {
	p := &Phone{platform: platform}

	var err error
	if platform == Android {
		p.device, err = newEmulator(appID)
	} else {
		p.device = newSimulator(appID)
	}

	if err != nil {
		return nil, err
	}

	return p, p.start()
}

func (p *Phone) start() error {
	if err := p.device.launch(); err != nil {
		return err
	}

	address, err := p.device.control()
	if err != nil {
		return err
	}

	p.url = "http://" + address

	// An app that has just been installed takes longer to start
	return p.waitFor(`typeof hlive !== "undefined" && hlive.ready`, startTimeouts*Timeout)
}

// Restart stops the app and starts it again, as it would be after being closed by its user.
func (p *Phone) Restart() error {
	if err := p.device.stop(); err != nil {
		return err
	}

	return p.start()
}

// Reset stops the app, deletes everything it has saved, and starts it again.
func (p *Phone) Reset() error {
	if err := errors.Join(p.device.stop(), p.device.clear()); err != nil {
		return err
	}

	return p.start()
}

// SetDark turns the phone's dark mode on or off. Look at both.
func (p *Phone) SetDark(dark bool) error {
	if err := p.device.setDark(dark); err != nil {
		return err
	}

	if err := p.WaitFor(fmt.Sprintf(`matchMedia("(prefers-color-scheme: dark)").matches === %t`, dark)); err != nil {
		return err
	}

	// The page knows before the screen has changed. The phone fades from one to the other, and touches are lost while it does. The
	// clock is the last to change on an iPhone.
	time.Sleep(2 * time.Second)

	return p.settle()
}

// Eval runs JavaScript in the page, as the body of an async function, and decodes what it returns into result, which can be
// nil.
func (p *Phone) Eval(js string, result any) error {
	err := p.eval(js, result)
	if !errors.Is(err, syscall.ECONNREFUSED) {
		return err
	}

	// The script wasn't sent, so it can be sent again. An emulator sometimes drops its connection to adb, and the way to the
	// app goes with it.
	address, err := p.device.control()
	if err != nil {
		return err
	}

	p.url = "http://" + address

	return p.eval(js, result)
}

func (p *Phone) eval(js string, result any) error {
	ctx, cancel := context.WithTimeout(context.Background(), Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.url, strings.NewReader(js))
	if err != nil {
		return fmt.Errorf("mobiletest: eval: %w", err)
	}

	req.Header.Set("X-Mobiletest", "1")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("mobiletest: eval: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("mobiletest: eval: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("mobiletest: eval: %w: %s", errAnswer, bytes.TrimSpace(body))
	}

	var answer struct {
		Value json.RawMessage `json:"value"`
		Error string          `json:"error"`
	}

	if err := json.Unmarshal(body, &answer); err != nil {
		return fmt.Errorf("mobiletest: eval: %w", err)
	}

	if answer.Error != "" {
		return fmt.Errorf("mobiletest: eval: %w: %s", errAnswer, answer.Error)
	}

	if result == nil {
		return nil
	}

	if err := json.Unmarshal(answer.Value, result); err != nil {
		return fmt.Errorf("mobiletest: eval result: %w", err)
	}

	return nil
}

// WaitFor runs JavaScript, an expression this time, until it's true.
func (p *Phone) WaitFor(expression string) error {
	return p.waitFor(expression, Timeout)
}

func (p *Phone) waitFor(expression string, timeout time.Duration) error {
	return waitUntil(expression, timeout, func() (bool, error) {
		var ok bool

		err := p.Eval("return !!("+expression+")", &ok)

		return ok, err
	})
}

func waitUntil(what string, timeout time.Duration, check func() (bool, error)) error {
	deadline := time.Now().Add(timeout)

	for {
		ok, err := check()
		if err == nil && ok {
			return nil
		}

		if time.Now().After(deadline) {
			return errors.Join(fmt.Errorf("mobiletest: %w for: %s", errGaveUp, what), err)
		}

		time.Sleep(50 * time.Millisecond)
	}
}

// settle waits for the page to have drawn what it has now, and for its animations to end.
func (p *Phone) settle() error {
	return p.Eval(`
		const ending = document.getAnimations().filter((a) => a.timeline === document.timeline &&
			a.effect.getComputedTiming().endTime !== Infinity);
		await Promise.race([Promise.allSettled(ending.map((a) => a.finished)), new Promise((done) => setTimeout(done, 1000))]);
		await new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)));`, nil)
}

// done is called after each step.
func (p *Phone) done(name string) error {
	time.Sleep(p.Pause)

	if p.steps == "" {
		return nil
	}

	p.step++

	return p.Snapshot(filepath.Join(p.steps, fmt.Sprintf("%03d-%s.png", p.step, fileName(name))))
}

// fileName leaves out what can't be in the name of a file.
func fileName(name string) string {
	const longest = 40

	name = strings.Join(strings.FieldsFunc(name, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9')
	}), "-")

	return name[:min(len(name), longest)]
}

// Tap touches the middle of the first element that matches a CSS selector. It waits for there to be one.
func (p *Phone) Tap(selector string) error {
	if err := p.touch(selector); err != nil {
		return err
	}

	return p.done("tap " + selector)
}

func (p *Phone) touch(selector string) error {
	if err := p.find(selector); err != nil {
		return err
	}

	if emulator, ok := p.device.(*emulator); ok {
		at, err := p.where(selector)
		if err != nil {
			return err
		}

		return emulator.input("tap", at.x(0), at.y(0))
	}

	return p.Eval(element(selector)+`
		const field = el.closest("input, textarea, select, [contenteditable]");
		if (field) field.focus(); else document.activeElement?.blur();
		el.click();`, nil)
}

// find waits for an element that isn't moving.
func (p *Phone) find(selector string) error {
	if err := p.WaitFor(fmt.Sprintf("document.querySelector(%s)", quote(selector))); err != nil {
		return err
	}

	if err := p.Eval(element(selector)+`el.scrollIntoView({block: "nearest", inline: "nearest"});`, nil); err != nil {
		return err
	}

	return p.settle()
}

func element(selector string) string {
	return "const el = document.querySelector(" + quote(selector) + ");\n"
}

func quote(text string) string {
	quoted, _ := json.Marshal(text)

	return string(quoted)
}

// place is the middle of an element, in CSS pixels, and how many of the screen's pixels there are to each.
type place struct {
	X, Y, Scale float64
}

func (at place) x(move float64) string { return strconv.Itoa(int((at.X + move) * at.Scale)) }
func (at place) y(move float64) string { return strconv.Itoa(int((at.Y + move) * at.Scale)) }

// where expects the web view to fill the screen, as it does in a Wails app.
func (p *Phone) where(selector string) (place, error) {
	var at place

	err := p.Eval(element(selector)+`
		const box = el.getBoundingClientRect(), view = window.visualViewport;
		return {X: box.x + box.width / 2 - view.offsetLeft, Y: box.y + box.height / 2 - view.offsetTop, Scale: devicePixelRatio};`, &at)

	return at, err
}

// Swipe touches the middle of an element, moves that many CSS pixels across and down, and lets go. Left and up are negative.
func (p *Phone) Swipe(selector string, across, down int) error {
	if err := p.find(selector); err != nil {
		return err
	}

	if emulator, ok := p.device.(*emulator); ok {
		at, err := p.where(selector)
		if err != nil {
			return err
		}

		if err := emulator.input("swipe", at.x(0), at.y(0), at.x(float64(across)), at.y(float64(down)), "300"); err != nil {
			return err
		}
	} else if err := p.Eval(element(selector)+fmt.Sprintf(`
		let scroller = el;
		const scrolls = (s) => %[1]d ? s.scrollWidth > s.clientWidth : s.scrollHeight > s.clientHeight;
		while (scroller.parentElement && !scrolls(scroller)) scroller = scroller.parentElement;
		scroller.scrollBy({left: %[1]d, top: %[2]d, behavior: "smooth"});
		await new Promise((done) => setTimeout(done, 600));`, -across, -down), nil); err != nil {
		return err
	}

	return p.done("swipe " + selector)
}

// Type types text into the field that has the focus. Tap it first.
func (p *Phone) Type(text string) error {
	if err := p.write(text); err != nil {
		return err
	}

	return p.done("type " + text)
}

func (p *Phone) write(text string) error {
	emulator, ok := p.device.(*emulator)

	// The input command has US keys, and that's all
	if ok && strings.IndexFunc(text, func(r rune) bool { return r < ' ' || r > '~' }) < 0 {
		return emulator.input("text", strings.ReplaceAll(text, " ", "%s"))
	}

	return p.Eval(`if (!document.execCommand("insertText", false, `+quote(text)+`)) throw "no field has the focus"`, nil)
}

// Clear empties the field that has the focus.
func (p *Phone) Clear() error {
	return p.Eval(`document.activeElement.select(); document.execCommand("delete");`, nil)
}

// Enter presses the return key.
func (p *Phone) Enter() error {
	if emulator, ok := p.device.(*emulator); ok {
		if err := emulator.input("keyevent", "KEYCODE_ENTER"); err != nil {
			return err
		}
	} else if err := p.Eval(`
		const el = document.activeElement;
		if (!el.dispatchEvent(new KeyboardEvent("keydown", {key: "Enter", code: "Enter", bubbles: true, cancelable: true}))) return;
		if (el.form) el.form.requestSubmit(); else el.dispatchEvent(new Event("change", {bubbles: true}));`, nil); err != nil {
		return err
	}

	return p.done("enter")
}

// Back presses Android's back button.
func (p *Phone) Back() error {
	emulator, ok := p.device.(*emulator)
	if !ok {
		return fmt.Errorf("mobiletest: %w", errNoBack)
	}

	if err := emulator.input("keyevent", "KEYCODE_BACK"); err != nil {
		return err
	}

	return p.done("back")
}

// WaitForKeyboard waits for the keyboard on the screen to have come up, or to have gone. It's only for Android.
func (p *Phone) WaitForKeyboard(shown bool) error {
	emulator, ok := p.device.(*emulator)
	if !ok {
		return nil
	}

	if err := waitUntil(fmt.Sprintf("the keyboard: %t", shown), Timeout, func() (bool, error) {
		out, err := emulator.adb("shell", "dumpsys", "input_method")

		return strings.Contains(string(out), "mInputShown=true") == shown, err
	}); err != nil {
		return err
	}

	// It slides
	time.Sleep(400 * time.Millisecond)

	return nil
}

// Snapshot saves a PNG of the phone's screen.
func (p *Phone) Snapshot(path string) error {
	if err := p.settle(); err != nil {
		return err
	}

	picture, err := p.device.screenshot()
	if err != nil {
		return err
	}

	if !bytes.HasPrefix(picture, []byte("\x89PNG")) {
		return fmt.Errorf("mobiletest: snapshot: %w", errPicture)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("mobiletest: snapshot: %w", err)
	}

	if err := os.WriteFile(path, picture, 0o600); err != nil {
		return fmt.Errorf("mobiletest: snapshot: %w", err)
	}

	return nil
}

// Recording is a video that's being made of a phone's screen.
type Recording struct {
	phone  *Phone
	finish func() error
}

// Record starts making an MP4 video of the phone's screen, until Stop is called. Android stops by itself after 3 minutes.
// A picture is saved after each step too, in a folder next to it: run.mp4 has its pictures in run-steps.
func (p *Phone) Record(path string) (*Recording, error) {
	steps := strings.TrimSuffix(path, filepath.Ext(path)) + "-steps"
	if err := os.MkdirAll(steps, 0o700); err != nil {
		return nil, fmt.Errorf("mobiletest: record: %w", err)
	}

	finish, err := p.device.record(path)
	if err != nil {
		return nil, err
	}

	p.steps, p.step = steps, 0

	return &Recording{phone: p, finish: finish}, nil
}

// Stop finishes the video.
func (r *Recording) Stop() error {
	r.phone.steps = ""

	return r.finish()
}

// run runs a command, and has what it said in the error if it fails.
func run(name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*Timeout)
	defer cancel()

	var out, problem bytes.Buffer

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout, cmd.Stderr = &out, &problem

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("mobiletest: %s %s: %w: %s", filepath.Base(name), strings.Join(args, " "), err, bytes.TrimSpace(problem.Bytes()))
	}

	return out.Bytes(), nil
}
