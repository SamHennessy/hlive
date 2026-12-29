# To-do: one list, three apps

A to-do list as a website, an iPhone app, and an Android app. What a to-do list *does* is written once. How it *looks*
is written three times, so each app follows the conventions of the place it's used.

| | [`web`](web) | [`ios`](ios) | [`android`](android) |
|---|---|---|---|
| Looks like | A card in the middle of the page | A large title and an inset grouped list | Material 3 |
| Add | A field at the top | The "New Item" row at the end of the list | A floating button opens a bottom sheet |
| Rename | Click the title | Tap the title | Tap the title, in the bottom sheet |
| Delete | A button in the row | Swipe the row to the left | A button in the row, then Undo in a snackbar |
| Filter | Links under the list | A segmented control | Filter chips |
| Saved in | `todo.json` | The app's own folder | The app's own folder |

All of it is Go and CSS. The apps have no JavaScript of their own.

## What's where

```
todo/       the list: adding, renaming, filtering, saving. It doesn't know about HLive, or phones
web/        main.go starts a web server     page.go is the page     assets/web.css is its look
ios/        main.go opens the app's window  page.go is the page     assets/ios.css is its look
android/    main.go opens the app's window  page.go is the page     assets/android.css is its look
```

Start with [`todo/list.go`](todo/list.go), then the `page.go` of one app. They all work the same way:

1. An event handler asks the list for a change, like `list.Add(title)`, and does nothing else.
2. The list tells every open page that it has changed, through `list.OnChange`.
3. The page's `refresh` shows what's in the list now. HLive works out what's different and sends only that.

So a change made anywhere is seen everywhere. Open the website in two tabs to see it.

`ios/build` and `android/build` are what Xcode and Gradle need. Most of it was made by
[Wails](https://v3.wails.io/), and you can leave it alone until you change the app's name or icon.

Run each of the commands below from this folder, `hlivedocs/examples/todo`.

## Run the website

```bash
go run ./web
```

Then open http://localhost:3000.

## Run the iPhone app

You need a Mac with [Xcode](https://developer.apple.com/xcode/), opened once so that it can finish installing, with an
iOS simulator. You also need Wails' command, the same version as in `go.mod`. If you have an older one, this replaces it:

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
```

```bash
cd ios && wails3 task ios:run
```

It starts a simulator if none is running, and opens its window. With Xcode 27 that's the Device Hub app, where you may
have to choose the iPhone in the list. The first build takes a few minutes. After each install the screen can stay
blank for up to 10 seconds before the list appears.

## Run the Android app

You need Wails' command, as above, a JDK (17 or 21), and the Android SDK. [Android
Studio](https://developer.android.com/studio) installs the last two. In its SDK Manager, add the NDK, and make an
emulator in its Device Manager. Without Android Studio, on a Mac:

```bash
brew install openjdk@21 && brew install --cask android-commandlinetools
```

```bash
sdkmanager --sdk_root="$HOME/Library/Android/sdk" "platform-tools" "emulator" "platforms;android-36" "build-tools;36.0.0" "ndk;29.0.14206865" "system-images;android-36;google_apis;arm64-v8a"
```

```bash
JAVA_HOME="$(brew --prefix openjdk@21)" AVDMANAGER_OPTS="-Dcom.android.sdkmanager.toolsdir=$HOME/Library/Android/sdk/cmdline-tools/latest" avdmanager create avd -n phone -k "system-images;android-36;google_apis;arm64-v8a" -d medium_phone
```

(`AVDMANAGER_OPTS` tells Homebrew's `avdmanager` which SDK to look in.) Start the emulator, leave it running, and start the app from another terminal:

```bash
"$HOME/Library/Android/sdk/emulator/emulator" -avd phone
```

```bash
cd android && wails3 task android:run
```

Type with the keyboard on the emulator's screen. To type with your computer's keyboard instead, set `hw.keyboard=yes` in
`~/.android/avd/phone.avd/config.ini` and restart the emulator. Android then hides its own keyboard, so set it back to
`no` to see how the app looks with it, and to run the tests.

## Tests

```bash
go test ./...
```

That tests the list, and each page in a desktop browser. It can't tell you how an app looks on a phone, because a phone's
web view, keyboard, and status bar are different. For that there are tests that use the real app, in the simulator and
the emulator. Build the app so that they can control it, then run them:

```bash
cd ios && wails3 task ios:run UITEST=true && UITEST_SNAPSHOTS=/tmp/todo-ios go test -tags uitest -run UI -v .
```

```bash
cd android && wails3 task android:run UITEST=true && UITEST_SNAPSHOTS=/tmp/todo-android go test -tags uitest -run UI -v .
```

They leave pictures, a video, and a picture of each step in the `UITEST_SNAPSHOTS` folder. **Look at them.** The tests can pass on
a screen that's wrong: while these apps were being written, that's how we found a keyboard covering the whole sheet, and a
clock that couldn't be seen in dark mode.

## Start your own app from this one

1. Copy the `todo` folder, and delete the apps you don't want.
2. In `go.mod`, change the module's name, delete the two `replace` lines, and run `go mod tidy`. Change the imports to
   match.
3. Replace the `todo` package with what your app does. Keep HLive out of it, and give it an `OnChange`.
4. Rewrite each `page.go` and its CSS. Keep the shape: handlers that ask for a change, and a `refresh` that shows it.
5. Change the app's name and its ID, which is `com.example.hlive.todo` here:
   - iOS: `ios/build/config.yml`, `ios/build/ios/Info.plist`, `ios/build/ios/Info.dev.plist`, and the ID in
     `ios/ui_test.go`
   - Android: `android/Taskfile.yml`, `android/build/config.yml`, `android/build/android/app/build.gradle`,
     `android/build/android/app/src/main/res/values/strings.xml`, and the ID in `android/ui_test.go`. The Java package
     stays as `com.wails.app`, because Wails looks for it there.
6. Change the icons: `ios/build/appicon.png`, and the `mipmap` folders in `android/build/android/app/src/main/res`.

Most of what's in the two `build` folders is Wails' own, including nearly all of the Java. What we changed, why, and when it
won't be needed any more is in [`android/build/README.md`](android/build/README.md) and
[`ios/build/README.md`](ios/build/README.md). Read them before you upgrade Wails.

If you use a coding agent, the [HLive plugin](../../../plugin) has a skill for each phone, `hlive-ios` and `hlive-android`.

## Not covered

Putting an app on your own phone, or in a store, needs signing with your own developer account. See [Wails'
documentation](https://v3.wails.io/). These apps have been tried in a simulator and an emulator, not on real phones.
