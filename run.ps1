# run.ps1 — build and demo hotreload on Windows
#
# Usage:
#   .\run.ps1              build hotreload + run demo against testserver
#   .\run.ps1 -Verbose     same but with debug logging
#   .\run.ps1 -BuildOnly   just compile hotreload.exe, don't run
#   .\run.ps1 -Test        run the test suite

param(
    [switch]$Verbose,
    [switch]$BuildOnly,
    [switch]$Test
)

$ErrorActionPreference = "Stop"

function Step($msg) { Write-Host "`n-> $msg" -ForegroundColor Cyan }
function Ok($msg)   { Write-Host "   OK: $msg" -ForegroundColor Green }
function Fail($msg) { Write-Host "   FAILED: $msg" -ForegroundColor Red; exit 1 }

# ── tests ─────────────────────────────────────────────────────────────────────
if ($Test) {
    Step "Running tests..."
    go test ./internal/... -v -count=1
    if ($LASTEXITCODE -ne 0) { Fail "Tests failed" }
    Ok "All tests passed"
    exit 0
}

# ── build hotreload ───────────────────────────────────────────────────────────
Step "Building hotreload..."
New-Item -ItemType Directory -Force -Path ".\bin" | Out-Null
go build -o ".\bin\hotreload.exe" .
if ($LASTEXITCODE -ne 0) { Fail "go build failed" }
Ok ".\bin\hotreload.exe ready"

if ($BuildOnly) { exit 0 }

# ── build testserver ──────────────────────────────────────────────────────────
Step "Building testserver..."
Push-Location testserver
go build -o "..\bin\testserver.exe" .
if ($LASTEXITCODE -ne 0) { Pop-Location; Fail "testserver build failed" }
Pop-Location
Ok ".\bin\testserver.exe ready"

# ── run demo ──────────────────────────────────────────────────────────────────
Step "Starting hotreload..."
Write-Host ""
Write-Host "  Edit testserver\main.go (change the 'message' constant) and save." -ForegroundColor Yellow
Write-Host "  The server will rebuild and restart automatically." -ForegroundColor Yellow
Write-Host "  Visit http://localhost:8080 to see it running." -ForegroundColor Yellow
Write-Host "  Press Ctrl+C to stop." -ForegroundColor Yellow
Write-Host ""

$buildCmd = "cd testserver && go build -o ..\bin\testserver.exe ."
$execCmd  = ".\bin\testserver.exe"

if ($Verbose) {
    & ".\bin\hotreload.exe" --root .\testserver --build $buildCmd --exec $execCmd -v
} else {
    & ".\bin\hotreload.exe" --root .\testserver --build $buildCmd --exec $execCmd
}
