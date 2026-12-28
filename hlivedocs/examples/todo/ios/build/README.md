# What's Wails', and what's ours

This folder is the iOS project that Wails v3.2.0 makes, with some changes. There's no Swift or Objective-C here, that's in
Wails' Go module.

| Ours | Why | When it can go |
|---|---|---|
| `UILaunchScreen` in `ios/Info.plist` and `ios/Info.dev.plist`, instead of `UILaunchStoryboardName` | Wails' names `LaunchScreen.storyboard`, but `wails3 task ios:run` doesn't build that into the app, so the screen was black while the app opened. It's also always white, and says "My Product" | When that task builds the storyboard, and you've made it look like your app |
| `UITEST` in `ios/Taskfile.yml` | Builds the app so that the UI tests can control it | Never, if you want those tests |
| iOS 17.5 as the oldest version, in both `Info` files, `config.yml`, and `../Taskfile.yml` | The CSS uses `light-dark()`, which is new in 17.5 | It's your choice, if you change the CSS |
| `NSAllowsArbitraryLoads` is off in `ios/Info.dev.plist` | The app doesn't load anything from the network | It's your choice |
| `check:wails3` in `Taskfile.yml`, and the tasks that depend on it | An older `wails3` fails with errors that don't say why | When `wails3` checks its own version |
| `show:simulator` in `ios/Taskfile.yml`, instead of `open -a Simulator` | Wails' only opens the simulator's window when it starts the simulator, so the app could be running where you can't see it. Xcode 27 also has no Simulator app: Device Hub shows it | When `wails3 task ios:run` always opens the window, in Device Hub too |
| Tasks for npm and bindings are taken out, in both `Taskfile.yml` files | The page is made in Go, so there's no front end to build | Never |
| The app's name and ID | They're the app's own | Never |

## Upgrading Wails

1. Make Wails' new project somewhere else, with the new version of `wails3`:

   ```bash
   mkdir /tmp/wails-new && cd /tmp/wails-new && wails3 generate build-assets -name todo -dir build
   ```

2. Compare it with this folder: `diff -r /tmp/wails-new/build/ios ios`.
   Some of Wails' files aren't here, because the build doesn't use them or makes its own: the storyboard, `main.m`,
   `project.pbxproj`, `icon.png`, `Assets.xcassets`, `scripts`, and the `.go` files.
3. Copy over what's new, and keep what's in the table above.
4. Run the UI tests, and watch the app open in light and in dark mode.
