# Tips: one page, six platforms

A tip calculator as a website, and as an app for macOS, Windows, Linux, iOS, and Android. It's the finished project from the
[Multi Platform guide](../../page/multiplatform.go), which explains how it's made and what to install.

```
calculator/   the page, and its stylesheets: app.css is shared, and each platform has one of its own
web/          the website
main.go       the app, for all five systems
menu.go       the app's menu, on a computer
build/        icons and settings for each system. Wails made most of it
wails.yaml    only for building the Android app on Windows
```

Run each of these commands from this folder, `hlivedocs/examples/tips`.

```bash
go run ./web
```

Then open http://localhost:3000. For the app, on the computer that you have:

```bash
go run .
```

The rest need Wails' command:

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
```

| | On its own system | On another |
|---|---|---|
| macOS | `wails3 task darwin:package` | `wails3 task darwin:package ARCH=arm64 EXTRA_TAGS=purego` |
| Windows | `wails3 task windows:build` | `wails3 task windows:build ARCH=amd64` |
| Linux | `wails3 task linux:build` | `wails3 task linux:build ARCH=amd64 EXTRA_TAGS=purego` |
| iOS | | `wails3 task ios:run`, on a Mac with Xcode |
| Android | | `wails3 task android:run`, on a Mac or Linux with Android Studio |

To build the Android app on Windows, follow the guide. The Windows app has been built, but not run on Windows yet.

## Tests

```bash
go test ./...
```

They use the page in a desktop browser. The code here is also shown in the guide, and a test in `hlivedocs/page` checks that
they're the same.

## Start your own app from this one

In `go.mod`, change the module's name, delete the two `replace` lines, and run `go mod tidy`. Then change the app's name and its
ID, `com.example.tips`, in `Taskfile.yml`, `wails.yaml`, and the files in `build`.

What we changed in Wails' files is in the guide, in the steps for the build files and Android. We also left out
`build/docker` and the pictures for a Mac disk image, as nothing here uses them.
