package page

import l "github.com/SamHennessy/hlive"

func AndroidApps(c *computerChoice) *l.Page {
	page := l.NewPage()

	guidePage(c, page, "HLive - Android", "Android", "/android-apps",
		l.T("div", l.Class("page-header"),
			l.T("h1", l.Class("page-title"), "Android"),
			l.T("p", l.Class("page-subtitle"), "Make an interactive Android app, step by step."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "overview"},
			l.T("p",
				"You'll start with an empty folder, and end with a tip calculator that runs on an Android phone. The app is made by ",
				externalLink("https://v3.wails.io/", "Wails"), ", and HLive works with it through a module called ", inlineCode("hlivewails"), ".",
			),
			appGuideAgentNote("hlive-android"),
			phonePictures(picture{"android-app.png", "The finished tip calculator on an Android phone, with a bill of 80.50, a tip of 12.08, and a total of 92.58"}),
			l.T("p", "This has been checked in the Android Emulator on a Mac, and not yet on a real phone. The steps for Windows have been checked on a Mac too, but not yet on Windows."),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "install"},
			l.T("h2", "What You Need"),
			l.T("ul",
				l.T("li", externalLink("https://go.dev/dl/", "Go"), "."),
				l.T("li",
					externalLink("https://developer.android.com/studio", "Android Studio"), ". In its SDK Manager, under SDK Tools, add \"NDK (Side by side)\". "+
						"In its Device Manager, make a phone with Android 16, or API 36.",
				),
				l.T("li", "Wails' command, ", inlineCode("wails3"), ", which builds the app:"),
			),
			highlightBlock("shell", "go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0"),
			l.T("p", "The build has to know where Android's tools and Java are. Android Studio comes with both:"),
			androidTools(c),
			l.T("p", "Put those in your shell's profile, or run them again in each new terminal."),
		),

		phoneAppProject(moduleStep(c)),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "build-files"},
			l.T("h2", "Step 2: The Android Project"),
			l.T("p", "An Android app needs an icon, settings, and a little Java. Wails makes all of that:"),
			c.steps(
				onComputer("mac linux",
					highlightBlock("shell", "wails3 generate build-assets -name tips -dir build -productname Tips -productidentifier com.example.tips"),
					l.T("p", "They're in a folder called ", inlineCode("build"), ". It has files for other systems too, which you can ignore."),
					appGuideNoFrontEnd(""),
					l.T("p", "Save this as ", inlineCode("Taskfile.yml"), ", next to ", inlineCode("main.go"), ". It's what ", inlineCode("wails3"), " reads to build your app:"),
					highlightBlock("yaml", `version: '3'

includes:
  common: ./build/Taskfile.yml
  android:
    taskfile: ./build/android/Taskfile.yml
    vars:
      APP_ID: com.example.tips

vars:
  APP_NAME: tips
  BIN_DIR: bin`),
					l.T("p",
						"The app's ID has to be different from every other app's. Start it with a domain name that you own, backwards. Android's own build file needs the "+
							"same one. In ", inlineCode("build/android/app/build.gradle"), ", change this line:",
					),
					highlightBlock("groovy", `applicationId = "com.example.tips"`),
					l.T("p", "The name that's shown under the icon is in ", inlineCode("build/android/app/src/main/res/values/strings.xml"), ":"),
					highlightBlock("xml", `<string name="app_name">Tips</string>`),
				),
				onComputer("windows",
					l.T("p", "Wake makes them each time that it builds, so there's only one file to write. Save this as ", inlineCode("wails.yaml"), ", next to ", inlineCode("main.go"), ":"),
					highlightBlock("yaml", `version: 3

project:
  name: tips
  product_name: Tips
  identifier: com.example.tips
  version: 1.0.0

frontend:
  disabled: true`),
					l.T("p",
						"The identifier has to be different from every other app's. Start it with a domain name that you own, backwards. Wails expects a front end that's built with npm, and yours is made in Go, so ",
						inlineCode("disabled"), " leaves that out.",
					),
				),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "run"},
			l.T("h2", "Step 3: Run It"),
			l.T("p", "Start the phone that you made in Android Studio's Device Manager, and wait for its home screen. Then:"),
			androidRun(c),
			l.T("p", "The first build takes a few minutes. Then you'll see:"),
			phonePictures(picture{"android-hello.png", "The top of an Android phone's screen, with the words Hello from Go"}),
			l.T("p", "The clock is there, but it's white on white. Step 5 has more about that."),
			c.steps(
				onComputer("mac linux", l.T("p", "Each run installs the app again, which deletes anything that it had saved.")),
				onComputer("windows",
					l.T("p", "The name under the icon is Wails App. To change it, copy the manifest that Wake made:"),
					highlightBlock("shell", `copy .wails\build\default\android-amd64\assets\android\app\src\main\AndroidManifest.xml .`),
					l.T("p", "In your copy, change this line:"),
					highlightBlock("xml", `android:label="Tips"`),
					l.T("p", "And add this to the end of ", inlineCode("wails.yaml"), ":"),
					highlightBlock("yaml", `android:
  manifest: AndroidManifest.xml`),
				),
			),
		),

		appGuideInteractive(interactiveStep{
			number: 4, device: "phone",
			result: phonePictures(picture{"android-plain.png", "The calculator on an Android phone without any styling, with a bill typed in and the number keys"}),
			notes:  []any{l.T("li", inlineCode("inputmode"), " brings up the number keys.")},
		}),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "look"},
			l.T("h2", "Step 5: Make It Look Like an Android App"),
			l.T("p",
				"Android's design system is called ", externalLink("https://m3.material.io/", "Material 3"), ". The page is right, so this only needs a stylesheet. Replace what's in ",
				inlineCode("assets/app.css"), ":",
			),
			highlightBlock("css", androidAppCSS),
			c.steps(
				onComputer("mac linux",
					l.T("p",
						"To have a dark clock on a light page, open ", inlineCode("build/android/app/src/main/res/values/themes.xml"), ", and replace the line for ",
						inlineCode("android:windowBackground"), " with these:",
					),
					highlightBlock("xml", multiAndroidTheme),
					l.T("p",
						"Android sometimes tells the page that nothing is covering it, and then the title is under the clock. In ",
						inlineCode("build/android/app/src/main/res/layout/activity_main.xml"), ", add this line to the ", inlineCode("FrameLayout"), ", so that the page starts below the clock:",
					),
					highlightBlock("xml", multiAndroidLayout),
				),
				onComputer("windows", l.T("p", "The clock stays white, and the title is sometimes under it. Wake makes the files that would fix those, and doesn't have a setting for them yet.")),
			),
			l.T("p", "Run it one more time:"),
			phonePictures(
				picture{"android-app.png", "The finished calculator in light mode, with an outlined text field, segmented buttons, and a card"},
				picture{"android-dark.png", "The same in dark mode"},
			),
			l.T("ul",
				l.T("li", inlineCode("--surface"), ", ", inlineCode("--primary"), ", and the rest are Material's own names for its colours."),
				l.T("li", inlineCode("env(safe-area-inset-top)"), " is how much of the page is under the clock. It's 0 when the page starts below it."),
				l.T("li", "The buttons are 48 pixels high, the smallest that Material recommends for something to touch."),
				l.T("li",
					"If someone changes to dark mode while the app is open, the clock stays dark until it's opened again. The ", externalLink(todoExample, "to-do example"),
					" has the Java that fixes this, in ", inlineCode("EdgeToEdge.java"), ".",
				),
			),
		),

		l.T("section", l.Class("content-section"), l.Attrs{"id": "next"},
			l.T("h2", "What to Know Next"),
			l.T("p", l.T("a", l.Attrs{"href": "/app-concepts"}, "App Concepts"), " has what's the same on every platform, such as how long a page lasts. On a phone, there's also:"),
			onComputer("windows", l.T("p", "Some of these change the app's Java. That's for the build on a Mac or Linux, as Wake makes its own each time.")),
			l.T("ul",
				l.T("li",
					l.T("strong", "Saving things. "), "Put files in the folder that ", inlineCode("application.Mobile.StoragePath()"),
					" gives you. Save after each change, as Android can stop an app that's in the background without telling it.",
				),
				l.T("li",
					l.T("strong", "Going back. "), "People expect it to close what's on top of the page, like a sheet. Add ", inlineCode("hlivewails.Back()"),
					" to the button that closes it, and going back clicks that button. On Android 16 this also needs ", inlineCode("handleBack"),
					" from the to-do example's ", inlineCode("MainActivity.java"), ".",
				),
				l.T("li",
					l.T("strong", "The keyboard. "), "The line that you added to ", inlineCode("activity_main.xml"), " makes the page shorter while the keyboard is up, so it doesn't cover your fields. "+
						"With Wake it can cover a field that's low on the page, so put fields near the top.",
				),
				l.T("li",
					l.T("strong", "Using git. "), "Leave out what the builds make: ", inlineCode("bin/"), ", ", inlineCode(".task/"), ", and in ", inlineCode("build/android/"),
					", ", inlineCode(".gradle/"), ", ", inlineCode("build/"), ", ", inlineCode("gen/"), ", ", inlineCode("overlay.json"), ", ", inlineCode("app/build/"),
					", and ", inlineCode("app/src/main/jniLibs/"), ". With Wake, it's ", inlineCode("bin/"), " and ", inlineCode(".wails/"), ".",
				),
				l.T("li",
					l.T("strong", "Testing. "), inlineCode("hlivewails/mobiletest"), " uses the app in the emulator from a Go test, and takes pictures and video. "+
						"The to-do example has tests that use it.",
				),
			),
		),
	)

	return page
}

// androidTools tells the build where Android's tools and Java are.
func androidTools(c *computerChoice) *l.Tag {
	return c.steps(
		onComputer("mac",
			highlightBlock("shell", `export ANDROID_HOME="$HOME/Library/Android/sdk"
export JAVA_HOME="/Applications/Android Studio.app/Contents/jbr/Contents/Home"`),
		),
		onComputer("linux",
			l.T("p",
				"Change the second line to the folder that you put "+
					"Android Studio in. These two lines haven't been tried on Linux yet.",
			),
			highlightBlock("shell", `export ANDROID_HOME="$HOME/Android/Sdk"
export JAVA_HOME="$HOME/android-studio/jbr"`),
		),
		onComputer("windows",
			highlightBlock("shell", `$env:ANDROID_HOME="$env:LOCALAPPDATA\Android\Sdk"
$env:JAVA_HOME="C:\Program Files\Android\Android Studio\jbr"
$env:Path+=";$env:ANDROID_HOME\platform-tools;$env:ANDROID_HOME\emulator"
$env:WAILS_EXP_USE_WAKE="1"`),
			l.T("p",
				"The last line turns on Wake, a new way for Wails to build apps. Its usual way can't build for Android on Windows yet. Wails says that Wake is experimental, so it may change.",
			),
		),
	)
}

// androidRun builds the Android app, and starts it on a phone.
func androidRun(c *computerChoice) *l.Tag {
	return c.steps(
		onComputer("mac linux", highlightBlock("shell", "wails3 task android:run")),
		onComputer("windows",
			highlightBlock("shell", "wails3 run --target android/amd64"),
			l.T("p",
				"On a PC with an ARM processor, use ", inlineCode("arm64"), " instead of ", inlineCode("amd64"), ". It shows the app's log until you press Ctrl+C.",
			),
		),
	)
}

const androidAppCSS = `:root {
	color-scheme: light dark;
	/* The same as the window, which is behind the clock */
	--surface: #ffffff;
	--on-surface: #1d1b20;
	--on-surface-variant: #49454f;
	--outline: #79747e;
	--primary: #6750a4;
	--secondary-container: #e8def8;
	--on-secondary-container: #4a4458;
	--surface-container: #f3edf7;
}

@media (prefers-color-scheme: dark) {
	:root {
		--surface: #121212;
		--on-surface: #e6e0e9;
		--on-surface-variant: #cac4d0;
		--outline: #938f99;
		--primary: #d0bcff;
		--secondary-container: #4a4458;
		--on-secondary-container: #e8def8;
		--surface-container: #211f26;
	}
}

* { box-sizing: border-box; }

body {
	margin: 0;
	padding: env(safe-area-inset-top) 16px env(safe-area-inset-bottom);
	background: var(--surface);
	color: var(--on-surface);
	font: 400 1rem/1.5 Roboto, sans-serif;
	-webkit-tap-highlight-color: transparent;
}

/* The top app bar */
h1 { margin: 0 0 16px; font-size: 1.375rem; font-weight: 400; line-height: 64px; }

/* An outlined text field, with its label on the outline */
.field { position: relative; display: block; margin-bottom: 24px; }

.field span {
	position: absolute;
	top: -8px;
	left: 12px;
	padding: 0 4px;
	background: var(--surface);
	color: var(--on-surface-variant);
	font-size: 0.75rem;
	line-height: 16px;
}

input {
	width: 100%;
	height: 56px;
	padding: 0 16px;
	border: 1px solid var(--outline);
	border-radius: 4px;
	outline: 0;
	background: none;
	color: inherit;
	font: inherit;
}

input:focus { border: 2px solid var(--primary); padding: 0 15px; }
.field:focus-within span { color: var(--primary); }

/* Segmented buttons */
.choices { display: flex; margin-bottom: 24px; }

button {
	flex: 1;
	height: 48px;
	border: 1px solid var(--outline);
	border-left-width: 0;
	background: none;
	color: inherit;
	font: 500 0.875rem Roboto, sans-serif;
}

button:first-child { border-left-width: 1px; border-radius: 24px 0 0 24px; }
button:last-child { border-radius: 0 24px 24px 0; }
button:active { background: var(--surface-container); }
button[aria-pressed="true"] { background: var(--secondary-container); color: var(--on-secondary-container); }

/* A card */
dl { margin: 0; padding: 8px 16px; background: var(--surface-container); border-radius: 12px; }
dl div { display: flex; align-items: center; justify-content: space-between; min-height: 48px; }
dd { margin: 0; }`
