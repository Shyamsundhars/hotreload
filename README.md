# hotreload

A Go CLI tool that watches a project directory for file changes, automatically rebuilds, and restarts your server.

```
hotreload --root .\myproject --build "go build -o .\bin\server.exe ." --exec ".\bin\server.exe"
```

---

## Quick start (Windows)

```powershell
# 1. Download dependencies
go mod tidy

# 2. Build and run the demo
.\run.ps1
```

Then visit **http://localhost:8080**, edit `testserver\main.go` (e.g. change the `message` constant), and save. The server restarts automatically within ~1 second.

```powershell
.\run.ps1 -Verbose   # show debug logs
.\run.ps1 -Test      # run the test suite
.\run.ps1 -BuildOnly # just compile hotreload.exe
```

---

## File structure

```
hotreload/
├── main.go                         entry point, CLI flags
├── go.mod / go.sum                 dependencies (only fsnotify)
├── run.ps1                         Windows build + demo script
├── internal/
│   ├── debounce/   coalesces rapid file saves into one rebuild trigger
│   ├── engine/     orchestrates the watch → build → run lifecycle
│   ├── filter/     decides which files/dirs to ignore
│   ├── process/    launches processes, streams output, kills process trees
│   └── watcher/    recursive fsnotify wrapper, watches new dirs dynamically
└── testserver/     simple HTTP server used for the demo
```

---

## How it works

1. **Watch** — `fsnotify` watches every directory under `--root` recursively.
2. **Debounce** — rapid saves (editors often write multiple events per save) are coalesced into one rebuild trigger after 150 ms of silence.
3. **Build** — runs your `--build` command. Output is prefixed with `[build]`.
4. **Run** — on a successful build, the old server is stopped and the new one starts. Stdout/stderr stream in real time.

### Key behaviours

- **First build happens immediately** — no need to save a file to trigger the first start.
- **New change during a build** — the old build is cancelled instantly. Only the latest code is compiled.
- **Build failure** — the old running server stays alive so you still have a live endpoint while fixing the error.
- **Process tree killing** — uses `taskkill /F /T /PID` to kill the server and every child process it spawned.
- **Crash loop protection** — if the server crashes 3 times within 2 seconds, hotreload stops auto-restarting. Save a file to try again.
- **Dynamic directory watching** — new folders created while the tool is running are watched automatically.

### What gets ignored

Directories: `.git`, `node_modules`, `vendor`, `.idea`, `.vscode`, `dist`, and all hidden directories.

Files: `*.tmp`, `*.swp`, `*.bak`, `Thumbs.db`, `desktop.ini`, and other editor temp files.

---

## Running your own project

```powershell
.\bin\hotreload.exe `
    --root   .\myproject `
    --build  "go build -o .\bin\server.exe .\cmd\server" `
    --exec   ".\bin\server.exe"
```
