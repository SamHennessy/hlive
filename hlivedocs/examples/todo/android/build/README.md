# What's Wails', and what's ours

This folder is the Android project that Wails v3.2.0 makes, with some changes. Wails' files are here because the app is built
from them. You shouldn't need to edit them.

In the Java, everything of ours says "Not from Wails". To find it all:

```bash
grep -rn "Not from Wails" android/app/src
```

## Java

About 2,700 of the 2,800 lines are Wails'. `WailsBridge.java`, `WailsJSBridge.java`, `WailsPathHandler.java`, and
`WailsForegroundService.java` are unchanged.

| Ours | Why | When it can go |
|---|---|---|
| `EdgeToEdge.java`, and the lines in `MainActivity.java` that use it | Android 15 and later draw the app under the system bars and the keyboard. Without this the keyboard covers the page, the title is under the clock, and turning on dark mode leaves the clock unreadable and a white flash behind the keyboard | When Wails' project does all of that itself. `android.css` gets the size of the bars from here, as `--inset-*`, so change those to `env(safe-area-inset-*)` at the same time |
| `handleBack` in `MainActivity.java`, instead of Wails' `onBackPressed` | Android 16 doesn't call `onBackPressed`, so going back left the app instead of closing a sheet | When Wails' `MainActivity.java` uses `getOnBackPressedDispatcher` |

## Other files

| Ours | Why | When it can go |
|---|---|---|
| `UITEST` in `android/Taskfile.yml` | Builds the app so that the UI tests can control it | Never, if you want those tests |
| `ANDROID_HOME` before `./gradlew` in `android/Taskfile.yml` | Wails finds the Android SDK, but doesn't tell Gradle where it is | When Wails sets it. Try a build with `ANDROID_HOME` unset |
| `JAVA_ROOT` in `android/Taskfile.yml`, and `JAVA_HOME` before `./gradlew` | Homebrew's JDK isn't in the PATH, and a `JAVA_HOME` left over from an old one stops Gradle. This finds one that works | When Wails looks for one itself |
| `show:keyboard` in `android/Taskfile.yml` | Turns off stylus handwriting in the emulator. With it on, the emulator can show a small toolbar instead of the keyboard | When the emulator shows the keyboard without it |
| `check:wails3` in `Taskfile.yml`, and the tasks that depend on it | An older `wails3` fails with errors that don't say why | When `wails3` checks its own version |
| Tasks for npm and bindings are taken out, in both `Taskfile.yml` files | The page is made in Go, so there's no front end to build | Never |
| `minSdk` 29 in `android/app/build.gradle`, and `MIN_SDK` in `android/Taskfile.yml` | Android 10 is the first with a dark mode setting | It's your choice |
| Permissions, and the service, are taken out of `AndroidManifest.xml` | This app doesn't use them. Put back the ones that yours needs, from Wails' own file | Never |
| `colors.xml`, `themes.xml`, and `strings.xml` in `res/values`, and `res/values-night` | The app's name, and its colors before the page is there | Never, they're part of the app's design |

## Upgrading Wails

1. Make Wails' new project somewhere else, with the new version of `wails3`:

   ```bash
   mkdir /tmp/wails-new && cd /tmp/wails-new && wails3 generate build-assets -name todo -dir build
   ```

2. Compare it with this folder: `diff -r /tmp/wails-new/build/android android`.
   Two of Wails' files aren't here, because the build doesn't use them: `main_android.go` and `scripts`.
3. Copy over what's new, and keep what's in the tables above.
4. To see if one of ours can go, take it out and run the UI tests on the newest Android. `TestUIAdd` fails if the keyboard covers
   the sheet, and `TestUIBack` if going back leaves the app. No test can see the clock or a white flash, so look at
   the pictures and the video too, in light and dark mode.
