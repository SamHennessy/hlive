---
description: Scaffold a complete, buildable new HLive project on disk
argument-hint: "[module-path] [dir]"
---

Scaffold a new HLive project that runs, not just code to copy.

Arguments (optional): `$ARGUMENTS`
- **module-path**: the Go module path, e.g. `github.com/you/myapp`.
- **dir**: target directory. Default: a new directory named after the last
  path segment of the module path, created in the current working directory.

If the module path is missing, ask for it. If `dir` already exists and is
non-empty, stop and confirm with the user before writing into it. Never
silently overwrite existing files.

## 1. Create the files

Use the layout and the code in the **hlive-project** skill, with these differences:

- One page, `page.Home`, and no `page/demo` or `src`.
- `Home` has one static element and one interactive one: a button with an
  `l.Box` counter, as in the **hlive-core** skill. Then the round trip is seen
  straight away.
- `assets/reset.css` and `assets/main.css`: a small reset, and a minimal layout
  (container width, spacing, a readable font). Link both in the page's head.
- `.gitignore` with `/bin/`, and a `justfile` with `build` (`go build -o ./bin/server .`)
  and `run` (`go run .`).

To check a name, run `go doc github.com/SamHennessy/hlive <Name>`. Don't invent helpers.

## 2. Initialize and check that it builds

Run these from `<dir>`, in order. Fix and retry any failure before reporting success:

1. `go mod init <module-path>`
2. `go get github.com/SamHennessy/hlive@latest` (`hhtml` and `hlivekit` are in the same module)
3. `go build -o /dev/null .`
4. `gofmt -l .` should print nothing

## 3. Report

Show the created file tree, then how to run it:

```
cd <dir>
go run .
# open http://localhost:3000
```

Point to the **hlive-core** and **hlive-project** skills for extending the app, and
`/hlive-component` for adding more pages and components.
