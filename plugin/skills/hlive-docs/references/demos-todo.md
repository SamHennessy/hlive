<!-- Generated from the hlivedocs pages by `make docs` in hlivedocs. Don't edit. -->

# To-Do Apps

One to-do list as a website, an iPhone app, and an Android app. You run them on your own computer.

## What It Is

A to-do list you can add to, rename, filter, and delete from, made three times over. What the list does is written once. How it looks is written for each place it's used, so each one follows that place's conventions: a card on the web, a grouped list with swipe to delete on iPhone, and Material 3 on Android.

## What It Demonstrates

- **Sharing the logic.** The `todo` package holds the list. It doesn't know about HLive or phones.
- **Apps that feel at home.** Each has its own page and stylesheet, and the apps have no JavaScript of their own.
- **Every page stays up to date.** A handler only asks for a change. The list tells each open page, which shows what's in it now. Open the website in two tabs to see it.

## Run the Website

You only need Go. From the top folder of the repository:

```shell
cd hlivedocs/examples/todo
```

```shell
go run ./web
```

Then open `http://localhost:3000`. The list is saved in `todo.json`. If something else is using that port, pick another with `go run ./web -addr localhost:3212`.

## Run the iPhone App

You need a Mac with Xcode, opened once so that it can finish installing, and an iOS simulator. You also need Wails' command. The [iOS guide](ios-apps.md) has more about setting this up.

```shell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
```

Then, from `hlivedocs/examples/todo`:

```shell
cd ios && wails3 task ios:run
```

The first build takes a few minutes.

## Run the Android App

You need Wails' command, as above, a JDK (17 or 21), the Android SDK with the NDK, and an emulator. The [Android guide](android-apps.md) shows how to get them. Start the emulator, then from `hlivedocs/examples/todo`:

```shell
cd android && wails3 task android:run
```

## Try the Apps Without a Phone

Built with the `server` tag, an app's page is served to your browser, with no Xcode or Android SDK. It shows how the page works, but not how it looks on a phone. From `hlivedocs/examples/todo/ios` or `hlivedocs/examples/todo/android`:

```shell
WAILS_SERVER_PORT=3213 go run -tags server .
```

Then open `http://localhost:3213`.

## Where to Look

In `hlivedocs/examples/todo`, start with `todo/list.go`, then the `page.go` in `web`, `ios`, or `android`. `README.md` says more, including how to test the apps and how to start your own from them.
