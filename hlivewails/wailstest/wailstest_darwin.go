package wailstest

/*
#cgo CFLAGS: -x objective-c -fblocks -fobjc-arc
#cgo LDFLAGS: -framework Cocoa -framework WebKit -framework AVFoundation -framework CoreMedia -framework CoreVideo

#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>
#import <AVFoundation/AVFoundation.h>

static WKWebView *wtFindWebView(NSView *view) {
	if ([view isKindOfClass:[WKWebView class]]) {
		return (WKWebView *)view;
	}

	for (NSView *sub in [view subviews]) {
		WKWebView *found = wtFindWebView(sub);
		if (found != nil) {
			return found;
		}
	}

	return nil;
}

// Returns the window's web view, or NULL if it doesn't have one yet.
static void *wtWebView(void *nsWindow) {
	__block WKWebView *found = nil;

	dispatch_sync(dispatch_get_main_queue(), ^{
		found = wtFindWebView([(__bridge NSWindow *)nsWindow contentView]);
	});

	return (__bridge void *)found;
}

// The window's title, copied into a new C string.
static char *wtTitle(void *nsWindow) {
	__block char *title = NULL;

	dispatch_sync(dispatch_get_main_queue(), ^{
		title = strdup([[(__bridge NSWindow *)nsWindow title] UTF8String]);
	});

	return title;
}

// A web view only takes key events when it's the one being typed in, in the active window.
static void wtFocus(void *nsWindow, void *webView) {
	dispatch_sync(dispatch_get_main_queue(), ^{
		NSWindow *window = (__bridge NSWindow *)nsWindow;

		[NSApp activateIgnoringOtherApps:YES];
		[window makeKeyAndOrderFront:nil];
		[window makeFirstResponder:(__bridge WKWebView *)webView];
	});
}

// Runs JavaScript and waits for the answer, which is copied into a new C string. Call it from any thread but the main one.
static char *wtEval(void *webView, const char *js, int timeoutMS, int *failed) {
	NSString *source = [NSString stringWithUTF8String:js];
	dispatch_semaphore_t done = dispatch_semaphore_create(0);
	__block char *answer = NULL;
	__block int bad = 0;

	dispatch_async(dispatch_get_main_queue(), ^{
		[(__bridge WKWebView *)webView callAsyncJavaScript:source arguments:nil inFrame:nil inContentWorld:[WKContentWorld pageWorld]
			completionHandler:^(id result, NSError *error) {
				if (error != nil) {
					bad = 1;
					answer = strdup([[error description] UTF8String]);
				} else if ([result isKindOfClass:[NSString class]]) {
					answer = strdup([(NSString *)result UTF8String]);
				} else {
					answer = strdup("");
				}

				dispatch_semaphore_signal(done);
			}];
	});

	if (dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, (int64_t)timeoutMS * NSEC_PER_MSEC)) != 0) {
		*failed = 1;

		return strdup("timed out");
	}

	*failed = bad;

	return answer;
}

// macOS makes one undo step of what's changed while it hands out an event. Our key presses don't come from it, so one
// undo would take back every key since the last real event. This sends an event that does nothing through the app, and
// waits for it, which ends the step as a real key would.
static void wtEndEvent(void) {
	static const short subtype = 0x7774;
	dispatch_semaphore_t done = dispatch_semaphore_create(0);
	__block id monitor = nil;

	dispatch_sync(dispatch_get_main_queue(), ^{
		monitor = [NSEvent addLocalMonitorForEventsMatchingMask:NSEventMaskApplicationDefined
			handler:^NSEvent *(NSEvent *event) {
				if ([event subtype] != subtype) {
					return event;
				}

				dispatch_semaphore_signal(done);

				return nil;
			}];

		[NSApp postEvent:[NSEvent otherEventWithType:NSEventTypeApplicationDefined location:NSZeroPoint modifierFlags:0
			timestamp:[[NSProcessInfo processInfo] systemUptime] windowNumber:0 context:nil subtype:subtype data1:0
			data2:0] atStart:NO];
	});

	dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, 2 * NSEC_PER_SEC));

	dispatch_sync(dispatch_get_main_queue(), ^{
		[NSEvent removeMonitor:monitor];
	});
}

// Sends a key press, down then up. Menu shortcuts are tried first, as macOS does.
static void wtKey(void *nsWindow, void *webView, unsigned short keyCode, const char *chars, const char *plainChars,
	unsigned long flags) {
	NSString *characters = [NSString stringWithUTF8String:chars];
	NSString *plain = [NSString stringWithUTF8String:plainChars];

	dispatch_sync(dispatch_get_main_queue(), ^{
		NSWindow *window = (__bridge NSWindow *)nsWindow;
		WKWebView *view = (__bridge WKWebView *)webView;

		NSEvent *down = [NSEvent keyEventWithType:NSEventTypeKeyDown location:NSZeroPoint modifierFlags:flags
			timestamp:[[NSProcessInfo processInfo] systemUptime] windowNumber:[window windowNumber] context:nil
			characters:characters charactersIgnoringModifiers:plain isARepeat:NO keyCode:keyCode];
		NSEvent *up = [NSEvent keyEventWithType:NSEventTypeKeyUp location:NSZeroPoint modifierFlags:flags
			timestamp:[[NSProcessInfo processInfo] systemUptime] windowNumber:[window windowNumber] context:nil
			characters:characters charactersIgnoringModifiers:plain isARepeat:NO keyCode:keyCode];

		if ((flags & NSEventModifierFlagCommand) && [[NSApp mainMenu] performKeyEquivalent:down]) {
			return;
		}

		[view keyDown:down];
		[view keyUp:up];
	});

	wtEndEvent();
}

// Clicks a point in the web view, measured from its top left like the page does.
static void wtClick(void *nsWindow, void *webView, double x, double y) {
	dispatch_sync(dispatch_get_main_queue(), ^{
		NSWindow *window = (__bridge NSWindow *)nsWindow;
		WKWebView *view = (__bridge WKWebView *)webView;
		NSPoint inView = NSMakePoint(x, [view isFlipped] ? y : [view bounds].size.height - y);
		NSPoint inWindow = [view convertPoint:inView toView:nil];

		NSEvent *down = [NSEvent mouseEventWithType:NSEventTypeLeftMouseDown location:inWindow modifierFlags:0
			timestamp:[[NSProcessInfo processInfo] systemUptime] windowNumber:[window windowNumber] context:nil
			eventNumber:0 clickCount:1 pressure:1];
		NSEvent *up = [NSEvent mouseEventWithType:NSEventTypeLeftMouseUp location:inWindow modifierFlags:0
			timestamp:[[NSProcessInfo processInfo] systemUptime] windowNumber:[window windowNumber] context:nil
			eventNumber:0 clickCount:1 pressure:0];

		[view mouseDown:down];
		[view mouseUp:up];
	});
}

// Saves what the web view is showing as a PNG. Returns 0 if it worked.
static int wtSnapshot(void *webView, const char *path, int timeoutMS) {
	NSString *file = [NSString stringWithUTF8String:path];
	dispatch_semaphore_t done = dispatch_semaphore_create(0);
	__block int failed = 1;

	dispatch_async(dispatch_get_main_queue(), ^{
		[(__bridge WKWebView *)webView takeSnapshotWithConfiguration:nil completionHandler:^(NSImage *image, NSError *error) {
			if (image != nil) {
				NSBitmapImageRep *rep = [[NSBitmapImageRep alloc] initWithData:[image TIFFRepresentation]];
				NSData *png = [rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];

				failed = [png writeToFile:file atomically:YES] ? 0 : 1;
			}

			dispatch_semaphore_signal(done);
		}];
	});

	if (dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, (int64_t)timeoutMS * NSEC_PER_MSEC)) != 0) {
		return 1;
	}

	return failed;
}

// A video being made, one picture of the web view at a time.
@interface WTRecording : NSObject
@property(strong) NSString *path;
@property(strong) AVAssetWriter *writer;
@property(strong) AVAssetWriterInput *input;
@property(strong) AVAssetWriterInputPixelBufferAdaptor *adaptor;
@property double lastTime;
@end

@implementation WTRecording
@end

static void *wtRecordStart(const char *path) {
	WTRecording *rec = [[WTRecording alloc] init];
	rec.path = [NSString stringWithUTF8String:path];
	rec.lastTime = -1;

	return (void *)CFBridgingRetain(rec);
}

// The video is the size of the first picture.
static BOOL wtRecordSetUp(WTRecording *rec, CGImageRef image) {
	// H.264 needs even sizes
	size_t width = CGImageGetWidth(image) & ~(size_t)1, height = CGImageGetHeight(image) & ~(size_t)1;
	NSURL *url = [NSURL fileURLWithPath:rec.path];

	[[NSFileManager defaultManager] removeItemAtURL:url error:nil];

	NSError *error = nil;
	rec.writer = [AVAssetWriter assetWriterWithURL:url fileType:AVFileTypeMPEG4 error:&error];
	if (rec.writer == nil) {
		return NO;
	}

	rec.input = [AVAssetWriterInput assetWriterInputWithMediaType:AVMediaTypeVideo outputSettings:@{
		AVVideoCodecKey: AVVideoCodecTypeH264, AVVideoWidthKey: @(width), AVVideoHeightKey: @(height),
	}];
	rec.input.expectsMediaDataInRealTime = YES;
	rec.adaptor = [AVAssetWriterInputPixelBufferAdaptor assetWriterInputPixelBufferAdaptorWithAssetWriterInput:rec.input
		sourcePixelBufferAttributes:@{
			(NSString *)kCVPixelBufferPixelFormatTypeKey: @(kCVPixelFormatType_32BGRA),
			(NSString *)kCVPixelBufferWidthKey: @(width), (NSString *)kCVPixelBufferHeightKey: @(height),
		}];

	[rec.writer addInput:rec.input];

	if (![rec.writer startWriting]) {
		return NO;
	}

	[rec.writer startSessionAtSourceTime:kCMTimeZero];

	return YES;
}

// Adds a picture of the web view as it is now, seconds is how long it's been since the first. Returns 0 if it worked.
static int wtRecordFrameInPool(void *recording, void *webView, double seconds, int timeoutMS);

// Go's threads have no autorelease pool, and without one every picture is kept. They're shared with the web view's own
// processes, which are stopped when there are too many, and that reloads the page.
static int wtRecordFrame(void *recording, void *webView, double seconds, int timeoutMS) {
	@autoreleasepool {
		return wtRecordFrameInPool(recording, webView, seconds, timeoutMS);
	}
}

static int wtRecordFrameInPool(void *recording, void *webView, double seconds, int timeoutMS) {
	WTRecording *rec = (__bridge WTRecording *)recording;
	dispatch_semaphore_t done = dispatch_semaphore_create(0);
	__block NSImage *picture = nil;

	dispatch_async(dispatch_get_main_queue(), ^{
		[(__bridge WKWebView *)webView takeSnapshotWithConfiguration:nil completionHandler:^(NSImage *image, NSError *error) {
			picture = image;
			dispatch_semaphore_signal(done);
		}];
	});

	if (dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, (int64_t)timeoutMS * NSEC_PER_MSEC)) != 0
		|| picture == nil) {
		return 1;
	}

	CGImageRef image = [picture CGImageForProposedRect:NULL context:nil hints:nil];
	if (image == NULL) {
		return 1;
	}

	if (rec.writer == nil && !wtRecordSetUp(rec, image)) {
		return 1;
	}

	// Each one has to be later than the last
	if (seconds <= rec.lastTime || !rec.input.readyForMoreMediaData) {
		return 0;
	}

	CVPixelBufferRef buffer = NULL;
	if (CVPixelBufferPoolCreatePixelBuffer(NULL, rec.adaptor.pixelBufferPool, &buffer) != kCVReturnSuccess) {
		return 1;
	}

	CVPixelBufferLockBaseAddress(buffer, 0);

	size_t width = CVPixelBufferGetWidth(buffer), height = CVPixelBufferGetHeight(buffer);
	CGColorSpaceRef colours = CGColorSpaceCreateDeviceRGB();
	CGContextRef context = CGBitmapContextCreate(CVPixelBufferGetBaseAddress(buffer), width, height, 8,
		CVPixelBufferGetBytesPerRow(buffer), colours, kCGImageAlphaNoneSkipFirst | kCGBitmapByteOrder32Little);

	CGContextDrawImage(context, CGRectMake(0, 0, width, height), image);
	CGContextRelease(context);
	CGColorSpaceRelease(colours);
	CVPixelBufferUnlockBaseAddress(buffer, 0);

	BOOL added = [rec.adaptor appendPixelBuffer:buffer withPresentationTime:CMTimeMakeWithSeconds(seconds, 600)];
	CVPixelBufferRelease(buffer);

	if (added) {
		rec.lastTime = seconds;
	}

	return added ? 0 : 1;
}

// Finishes the file. Returns 0 if it worked.
static int wtRecordStop(void *recording, int timeoutMS) {
	WTRecording *rec = CFBridgingRelease(recording);

	if (rec.writer == nil) {
		return 1;
	}

	dispatch_semaphore_t done = dispatch_semaphore_create(0);

	[rec.input markAsFinished];
	[rec.writer finishWritingWithCompletionHandler:^{
		dispatch_semaphore_signal(done);
	}];

	if (dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, (int64_t)timeoutMS * NSEC_PER_MSEC)) != 0) {
		return 1;
	}

	return rec.writer.status == AVAssetWriterStatusCompleted ? 0 : 1;
}
*/
import "C"

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Timeout is how long to wait for the window, a script, or a condition.
var Timeout = 10 * time.Second

// Modifier is a key that's held down while another is pressed.
type Modifier uint

// From NSEventModifierFlags
const (
	Shift   Modifier = 1 << 17
	Control Modifier = 1 << 18
	Option  Modifier = 1 << 19
	Command Modifier = 1 << 20
)

const (
	flagNumericPad = 1 << 21
	flagFunction   = 1 << 23
)

type key struct {
	code  uint16
	chars string
	flags uint
}

// The names are the ones a browser uses for KeyboardEvent.key
var keys = map[string]key{
	"Enter":      {code: 36, chars: "\r"},
	"Tab":        {code: 48, chars: "\t"},
	"Backspace":  {code: 51, chars: "\x7f"},
	"Escape":     {code: 53, chars: "\x1b"},
	"Delete":     {code: 117, chars: "\uf728", flags: flagFunction},
	"Home":       {code: 115, chars: "\uf729", flags: flagFunction},
	"End":        {code: 119, chars: "\uf72b", flags: flagFunction},
	"PageUp":     {code: 116, chars: "\uf72c", flags: flagFunction},
	"PageDown":   {code: 121, chars: "\uf72d", flags: flagFunction},
	"ArrowLeft":  {code: 123, chars: "\uf702", flags: flagFunction | flagNumericPad},
	"ArrowRight": {code: 124, chars: "\uf703", flags: flagFunction | flagNumericPad},
	"ArrowDown":  {code: 125, chars: "\uf701", flags: flagFunction | flagNumericPad},
	"ArrowUp":    {code: 126, chars: "\uf700", flags: flagFunction | flagNumericPad},
}

// Where the letters and digits are on a US keyboard. Other characters are sent as if from the first key, the page
// still gets the right text.
var keyCodes = map[rune]uint16{
	'a': 0, 's': 1, 'd': 2, 'f': 3, 'h': 4, 'g': 5, 'z': 6, 'x': 7, 'c': 8, 'v': 9, 'b': 11, 'q': 12, 'w': 13, 'e': 14,
	'r': 15, 'y': 16, 't': 17, '1': 18, '2': 19, '3': 20, '4': 21, '6': 22, '5': 23, '9': 25, '7': 26, '8': 28, '0': 29,
	'o': 31, 'u': 32, 'i': 34, 'p': 35, 'l': 37, 'j': 38, 'k': 40, 'n': 45, 'm': 46, ' ': 49,
}

// Window is the window of a Wails app that's running.
type Window struct {
	// Pause is how long to wait after each key press and click. Set it when recording, so there's time to see what
	// each one did.
	Pause time.Duration

	nsWindow unsafe.Pointer
	webView  unsafe.Pointer
}

// Attach waits for the window to be on screen with a web view. Don't call it, or anything else here, from the main
// thread, that's the one running the app.
func Attach(window *application.WebviewWindow) (*Window, error) {
	deadline := time.Now().Add(Timeout)

	for time.Now().Before(deadline) {
		if ns := window.NativeWindow(); ns != nil {
			if wv := C.wtWebView(ns); wv != nil {
				w := &Window{nsWindow: ns, webView: wv}
				w.Focus()

				return w, nil
			}
		}

		time.Sleep(50 * time.Millisecond)
	}

	return nil, errors.New("wailstest: the window has no web view")
}

// Focus brings the window to the front, and has its web view take the keyboard.
func (w *Window) Focus() {
	C.wtFocus(w.nsWindow, w.webView)
}

// Title is what's in the window's title bar.
func (w *Window) Title() string {
	title := C.wtTitle(w.nsWindow)
	defer C.free(unsafe.Pointer(title))

	return C.GoString(title)
}

// Eval runs JavaScript in the page, as the body of an async function, and decodes what it returns into result, which
// can be nil. For example:
//
//	var top float64
//	err := w.Eval(`return document.scrollingElement.scrollTop`, &top)
func (w *Window) Eval(js string, result any) error {
	source := C.CString("return JSON.stringify(await (async () => {" + js + "\n})() ?? null)")
	defer C.free(unsafe.Pointer(source))

	var failed C.int

	answer := C.wtEval(w.webView, source, C.int(Timeout.Milliseconds()), &failed)
	defer C.free(unsafe.Pointer(answer))

	if failed != 0 {
		return fmt.Errorf("wailstest: eval: %s", C.GoString(answer))
	}

	if result == nil {
		return nil
	}

	if err := json.Unmarshal([]byte(C.GoString(answer)), result); err != nil {
		return fmt.Errorf("wailstest: eval result: %w", err)
	}

	return nil
}

// WaitFor runs JavaScript, an expression this time, until it's true.
func (w *Window) WaitFor(expression string) error {
	deadline := time.Now().Add(Timeout)

	for {
		var ok bool

		err := w.Eval("return !!("+expression+")", &ok)
		if err == nil && ok {
			return nil
		}

		if time.Now().After(deadline) {
			if err != nil {
				return fmt.Errorf("wailstest: gave up waiting for: %s: %w", expression, err)
			}

			return fmt.Errorf("wailstest: gave up waiting for: %s", expression)
		}

		time.Sleep(20 * time.Millisecond)
	}
}

// Frame waits for the page to have drawn what it has now.
func (w *Window) Frame() error {
	return w.Eval(`await new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)))`, nil)
}

// Key presses a key. The name is the one a browser gives it, "Enter" or "ArrowDown", or a single character.
func (w *Window) Key(name string, modifiers ...Modifier) error {
	k, found := keys[name]
	if !found {
		runes := []rune(name)
		if len(runes) != 1 {
			return fmt.Errorf("wailstest: unknown key %q", name)
		}

		k = key{code: keyCodes[runes[0]], chars: name}
	}

	flags := k.flags
	for _, modifier := range modifiers {
		flags |= uint(modifier)
	}

	chars := C.CString(k.chars)
	defer C.free(unsafe.Pointer(chars))

	// What macOS calls the characters ignoring modifiers still has Shift applied, and it's what a menu shortcut like
	// Shift+Command+Z is matched against
	shifted := k.chars
	if flags&uint(Shift) != 0 {
		shifted = strings.ToUpper(shifted)
	}

	plain := C.CString(shifted)
	defer C.free(unsafe.Pointer(plain))

	C.wtKey(w.nsWindow, w.webView, C.ushort(k.code), chars, plain, C.ulong(flags))
	time.Sleep(w.Pause)

	return nil
}

// Type presses the key for each character, a line break is the Enter key.
func (w *Window) Type(text string) error {
	for _, r := range text {
		name := string(r)
		if r == '\n' {
			name = "Enter"
		}

		if err := w.Key(name); err != nil {
			return err
		}
	}

	return nil
}

// Click presses the mouse button at a point in the page, in CSS pixels from its top left.
func (w *Window) Click(x, y float64) {
	C.wtClick(w.nsWindow, w.webView, C.double(x), C.double(y))
	time.Sleep(w.Pause)
}

// Snapshot saves a PNG of what the web view is showing.
func (w *Window) Snapshot(path string) error {
	file := C.CString(path)
	defer C.free(unsafe.Pointer(file))

	if C.wtSnapshot(w.webView, file, C.int(Timeout.Milliseconds())) != 0 {
		return fmt.Errorf("wailstest: snapshot to %s failed", path)
	}

	return nil
}

// framesPerSecond is how often a recording takes a picture, if the web view can keep up.
const framesPerSecond = 30

// Recording is a video that's being made of a window.
type Recording struct {
	stop   chan struct{}
	done   chan struct{}
	frames int
	err    error
}

// Record starts making an MP4 video of what the web view shows, until Stop is called. It's made from pictures of the
// web view, so it has the page and nothing else: not the mouse pointer, the menus, or the window's frame.
func (w *Window) Record(path string) *Recording {
	file := C.CString(path)
	defer C.free(unsafe.Pointer(file))

	rec := &Recording{stop: make(chan struct{}), done: make(chan struct{})}
	native := C.wtRecordStart(file)

	go func() {
		defer close(rec.done)

		start := time.Now()
		tick := time.NewTicker(time.Second / framesPerSecond)
		defer tick.Stop()

		for running := true; running; {
			select {
			case <-rec.stop:
				// One last picture, of how it ended
				running = false
			case <-tick.C:
			}

			if C.wtRecordFrame(native, w.webView, C.double(time.Since(start).Seconds()), C.int(Timeout.Milliseconds())) == 0 {
				rec.frames++
			}
		}

		if C.wtRecordStop(native, C.int(Timeout.Milliseconds())) != 0 {
			rec.err = fmt.Errorf("wailstest: recording to %s failed", path)
		} else if rec.frames == 0 {
			rec.err = fmt.Errorf("wailstest: recording to %s has no pictures", path)
		}
	}()

	return rec
}

// Stop finishes the video.
func (r *Recording) Stop() error {
	close(r.stop)
	<-r.done

	return r.err
}
