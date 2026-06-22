<#
.SYNOPSIS
    Installs Docxer binaries (crawl.exe, index.exe, ctl.exe, serve.exe, mcp.exe) on Windows.

.DESCRIPTION
    Downloads prebuilt binaries from GitHub releases or builds from Go source.
    Adds the install directory to the user PATH and optionally creates a scheduled task.

.PARAMETER Prefix
    Install directory (default: $env:LOCALAPPDATA\docxer).

.PARAMETER FromSource
    Build from Go source using 'go install'.

.PARAMETER Version
    GitHub release version tag to download (default: latest).

.PARAMETER Uninstall
    Remove all installed files and PATH entries.

.PARAMETER Help
    Show this help message.

.EXAMPLE
    .\install.ps1
    .\install.ps1 -Prefix C:\tools\docxer
    .\install.ps1 -FromSource
    .\install.ps1 -Uninstall
    .\install.ps1 -Version v1.0.0
#>

param(
    [string]$Prefix = "",
    [switch]$FromSource = $false,
    [string]$Version = "latest",
    [switch]$Uninstall = $false,
    [switch]$Help = $false
)

$Repo = "neowspack/docxer"
$Binaries = @("crawl", "index", "ctl", "serve", "mcp")
$ScriptPath = Split-Path -Parent $MyInvocation.MyCommand.Definition
$ProjectRoot = Split-Path -Parent $ScriptPath

if (-not $Prefix) {
    $Prefix = Join-Path $env:LOCALAPPDATA "docxer"
}

if ($Help) {
    Write-Host @"
Docxer Installer (PowerShell)

Installs crawl, index, ctl, serve, mcp binaries on Windows.

USAGE:
    install.ps1 [OPTIONS]

OPTIONS:
    -Prefix <dir>      Install directory (default: `$env:LOCALAPPDATA\docxer)
    -FromSource        Build from Go source instead of downloading
    -Version <ver>     Download specific version tag (default: latest)
    -Uninstall         Remove all installed files
    -Help              Show this help

EXAMPLES:
    powershell -c "iwr -useb https://raw.githubusercontent.com/neowspack/docxer/main/install/install.ps1 | iex"
    powershell -c "iwr -useb ... | iex" -Args "-Prefix C:\tools\docxer"
"@
    exit 0
}

$ConfigDir = Join-Path $env:APPDATA "docxer"
$DataDir = Join-Path $env:LOCALAPPDATA "docxer-data"
$DownloadBase = "https://github.com/$Repo/releases/latest/download"
$GitRaw = "https://raw.githubusercontent.com/$Repo/main"

function Write-Info  { Write-Host " INFO $args" -ForegroundColor Yellow }
function Write-Ok    { Write-Host "   OK $args" -ForegroundColor Green }
function Write-Fail  { Write-Host " FAIL $args" -ForegroundColor Red }
function Write-Head  { Write-Host "`n=== $args ===" -ForegroundColor Cyan }
function Confirm-Yield {
    param([string]$Message)
    $answer = Read-Host "`n  ??? $Message [y/N]"
    return $answer -match '^(y|yes)$'
}

function Detect-Arch {
    $arch = $env:PROCESSOR_ARCHITECTURE
    if ($arch -eq "AMD64") { return "amd64" }
    if ($arch -eq "ARM64") { return "arm64" }
    if ($arch -eq "x86") {
        if ($env:PROCESSOR_ARCHITEW6432 -eq "AMD64") { return "amd64" }
    }
    throw "Unsupported architecture: $arch"
}

function Check-Prereqs {
    $missing = @()
    if (-not (Get-Command curl -ErrorAction SilentlyContinue) -and
        -not (Get-Command wget -ErrorAction SilentlyContinue) -and
        -not (Get-Command Invoke-WebRequest -ErrorAction SilentlyContinue)) {
        $missing += "curl, wget, or Invoke-WebRequest"
    }
    if (-not (Get-Command tar -ErrorAction SilentlyContinue)) {
        $missing += "tar"
    }
    if ($FromSource -and -not (Get-Command go -ErrorAction SilentlyContinue)) {
        $missing += "Go compiler"
    }
    if ($missing.Count -gt 0) {
        throw "Missing required tools: $($missing -join ', ')"
    }
}

function Download-File {
    param([string]$Url, [string]$OutFile)
    if (Get-Command curl -ErrorAction SilentlyContinue) {
        curl.exe -sfL $Url -o $OutFile 2>$null
        return $LASTEXITCODE -eq 0
    }
    if (Get-Command wget -ErrorAction SilentlyContinue) {
        wget.exe -q $Url -O $OutFile 2>$null
        return $LASTEXITCODE -eq 0
    }
    try {
        Invoke-WebRequest -Uri $Url -OutFile $OutFile -UseBasicParsing -ErrorAction Stop
        return $true
    } catch {
        return $false
    }
}

function Get-SHA256 {
    param([string]$Path)
    if (Get-Command "certutil" -ErrorAction SilentlyContinue) {
        $hash = certutil -hashfile $Path SHA256 | Select-Object -Skip 1 -First 1
        return $hash.Trim() -replace ' ', ''
    }
    if (Get-Command "Get-FileHash" -ErrorAction SilentlyContinue) {
        return (Get-FileHash $Path -Algorithm SHA256).Hash.ToLower()
    }
    return $null
}

function Build-FromSource {
    Write-Head "Building from source"
    $tmpDir = Join-Path $env:TMP "docxer-build-$([System.IO.Path]::GetRandomFileName())"
    New-Item -ItemType Directory -Path $tmpDir -Force | Out-Null
    Write-Progress -Activity "Building from source" -Status "Compiling" -PercentComplete 0

    $goModPath = Join-Path $ProjectRoot "go.mod"
    if (Test-Path $goModPath) {
        Write-Info "Building in project directory: $ProjectRoot"
        $env:GOBIN = $tmpDir
        Push-Location $ProjectRoot
        try {
            $i = 0
            foreach ($bin in $Binaries) {
                $pct = [int](($i / $Binaries.Count) * 100)
                Write-Progress -Activity "Building from source" -Status "go build $bin" -PercentComplete $pct
                $out = Join-Path $tmpDir "$bin.exe"
                go build -o $out "./cmd/$bin/"
                if ($LASTEXITCODE -ne 0) { throw "Build failed for $bin" }
                $i++
            }
        } finally {
            Pop-Location
        }
    } else {
        Write-Info "Downloading module and building with 'go install'"
        $env:GOPATH = Join-Path $tmpDir "gopath"
        $env:GOBIN = $tmpDir
        New-Item -ItemType Directory -Path $env:GOPATH -Force | Out-Null
        $pkg = "github.com/$Repo/cmd/..."
        if ($Version -ne "latest") { $pkg = "$pkg@$Version" } else { $pkg = "$pkg@latest" }
        $env:GOFLAGS = "-mod=mod"
        go install $pkg
        if ($LASTEXITCODE -ne 0) { throw "go install failed" }
        $gobin = Join-Path $tmpDir "gopath\bin"
        if (Test-Path $gobin) {
            Get-ChildItem $gobin -Filter "*.exe" | ForEach-Object {
                Copy-Item $_.FullName (Join-Path $tmpDir $_.Name) -Force
            }
        }
    }

    foreach ($bin in $Binaries) {
        $binPath = Join-Path $tmpDir "$bin.exe"
        if (-not (Test-Path $binPath)) {
            throw "Binary '$bin.exe' not produced by build"
        }
    }

    Write-Progress -Activity "Building from source" -Completed
    return $tmpDir
}

function Download-Prebuilt {
    param([string]$Arch)
    Write-Head "Downloading prebuilt binaries"

    $tmpDir = Join-Path $env:TMP "docxer-install-$([System.IO.Path]::GetRandomFileName())"
    New-Item -ItemType Directory -Path $tmpDir -Force | Out-Null

    $archive = "docxer_windows_${Arch}.zip"
    $url = "$DownloadBase/$archive"
    $shaUrl = "$url.sha256"

    Write-Info "Downloading $url"
    Write-Progress -Activity "Downloading prebuilt binaries" -Status "Downloading archive" -PercentComplete 20
    if (-not (Download-File -Url $url -OutFile (Join-Path $tmpDir $archive))) {
        throw "Download failed from $url"
    }

    Write-Progress -Activity "Downloading prebuilt binaries" -Status "Verifying checksum" -PercentComplete 40
    $shaFile = Join-Path $tmpDir "$archive.sha256"
    if (Download-File -Url $shaUrl -OutFile $shaFile) {
        $expected = (Get-Content $shaFile).Trim().Split(' ')[0].Trim()
        $actual = Get-SHA256 -Path (Join-Path $tmpDir $archive)
        if ($actual -and $expected -ne $actual) {
            throw "SHA256 mismatch`n  Expected: $expected`n  Actual:   $actual"
        }
        Write-Ok "Checksum verified"
    } else {
        Write-Info "No checksum file, skipping verification"
    }

    Write-Progress -Activity "Downloading prebuilt binaries" -Status "Extracting archive" -PercentComplete 60
    $extractDir = Join-Path $tmpDir "bin"
    New-Item -ItemType Directory -Path $extractDir -Force | Out-Null
    if (Get-Command "tar" -ErrorAction SilentlyContinue) {
        tar -xzf (Join-Path $tmpDir $archive) -C $extractDir
    } else {
        Expand-Archive -Path (Join-Path $tmpDir $archive) -DestinationPath $extractDir -Force
    }

    if (-not (Get-ChildItem $extractDir -Filter "*.exe" | Select-Object -First 1)) {
        Get-ChildItem $tmpDir -Filter "*.exe" | ForEach-Object {
            Copy-Item $_.FullName (Join-Path $extractDir $_.Name) -Force
        }
    }

    foreach ($bin in $Binaries) {
        $binPath = Join-Path $extractDir "$bin.exe"
        if (-not (Test-Path $binPath)) {
            throw "Binary '$bin.exe' not found in archive"
        }
    }

    Write-Progress -Activity "Downloading prebuilt binaries" -Completed
    return $extractDir
}

function Install-Binaries {
    param([string]$SourceDir)
    Write-Head "Installing binaries"

    if (Test-Path $Prefix) {
        if (-not (Confirm-Yield "Install directory '$Prefix' exists. Overwrite?")) {
            Write-Info "Skipping reinstall"
            return $false
        }
        Remove-Item -Path $Prefix -Recurse -Force
    }

    New-Item -ItemType Directory -Path $Prefix -Force | Out-Null

    foreach ($bin in $Binaries) {
        $binPath = Join-Path $SourceDir "$bin.exe"
        if (-not (Test-Path $binPath)) {
            throw "Binary '$bin.exe' not found at $binPath"
        }
        Copy-Item $binPath (Join-Path $Prefix "$bin.exe") -Force
        Write-Ok "Installed $bin.exe"
    }
    return $true
}

function Add-ToPath {
    $currentPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if ($currentPath -split ";" -contains $Prefix) {
        Write-Info "Directory already in PATH"
        return
    }
    $newPath = "$Prefix;$currentPath"
    [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
    $env:Path = "$Prefix;$env:Path"
    Write-Ok "Added $Prefix to user PATH"
}

function Install-Config {
    Write-Head "Configuring"

    New-Item -ItemType Directory -Path $ConfigDir -Force | Out-Null

    $sitesSrc = $null
    $localSites = Join-Path $ProjectRoot "bin\data\sites.json"
    if (Test-Path $localSites) {
        $sitesSrc = $localSites
    } else {
        $tmpSites = Join-Path $env:TMP "docxer-sites.json"
        $sitesUrl = "$GitRaw/bin/data/sites.json"
        Write-Info "Downloading default sites.json"
        if (Download-File -Url $sitesUrl -OutFile $tmpSites) {
            $sitesSrc = $tmpSites
        }
    }

    $sitesTarget = Join-Path $ConfigDir "sites.json"
    if ($sitesSrc) {
        if (Test-Path $sitesTarget) {
            if (Confirm-Yield "Overwrite existing $sitesTarget?") {
                Copy-Item $sitesSrc $sitesTarget -Force
                Write-Ok "Copied sites.json"
            } else {
                Write-Info "Keeping existing sites.json"
            }
        } else {
            Copy-Item $sitesSrc $sitesTarget -Force
            Write-Ok "Copied sites.json"
        }
    } else {
        Write-Info "Could not obtain sites.json, skipping"
    }

    $configTarget = Join-Path $ConfigDir "config.json"
    if (-not (Test-Path $configTarget)) {
        $configContent = @"
{
  "data_dir": "$( $DataDir -replace '\\', '\\' )",
  "cache_size": 10,
  "ai": {
    "base_url": "https://opencode.ai/zen/v1/chat/completions",
    "model": "mimo-v2.5-free",
    "api_key": "public",
    "max_retries": 3,
    "batch_size": 5
  },
  "serve": {
    "host": "0.0.0.0",
    "port": 8080
  }
}
"@
        Set-Content -Path $configTarget -Value $configContent
        Write-Ok "Created $configTarget"
    } else {
        Write-Info "Config already exists: $configTarget"
    }
}

function Install-ScheduledTask {
    Write-Head "Creating scheduled task"
    if (-not (Confirm-Yield "Create scheduled task to start Docxer serve at user login?")) {
        return
    }

    $servePath = Join-Path $Prefix "serve.exe"
    if (-not (Test-Path $servePath)) {
        Write-Fail "serve.exe not found at $servePath"
        return
    }

    $taskName = "DocxerServe"
    $existing = Get-ScheduledTask -TaskName $taskName -ErrorAction SilentlyContinue
    if ($existing) {
        if (-not (Confirm-Yield "Scheduled task '$taskName' already exists. Overwrite?")) {
            Write-Info "Keeping existing task"
            return
        }
        Unregister-ScheduledTask -TaskName $taskName -Confirm:$false
    }

    $action = New-ScheduledTaskAction -Execute $servePath -Argument "--config `"$ConfigDir\config.json`""
    $trigger = New-ScheduledTaskTrigger -AtLogOn
    $principal = New-ScheduledTaskPrincipal -UserId $env:USERNAME -LogonType Interactive -RunLevel Limited
    $settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -RestartInterval (New-TimeSpan -Minutes 1) -RestartCount 10

    Register-ScheduledTask -TaskName $taskName -Action $action -Trigger $trigger -Principal $principal -Settings $settings -Description "Docxer Documentation Server" -Force | Out-Null
    Write-Ok "Created scheduled task '$taskName'"
    Write-Info "Start manually: Start-ScheduledTask -TaskName '$taskName'"
}

function Do-Uninstall {
    Write-Head "Uninstalling Docxer"

    $prefixExists = Test-Path $Prefix
    $configExists = Test-Path $ConfigDir

    if (-not $prefixExists -and -not $configExists) {
        Write-Info "No Docxer installation found"
        return
    }

    if ($prefixExists) {
        Remove-Item -Path $Prefix -Recurse -Force
        Write-Ok "Removed $Prefix"
    }

    $currentPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if ($currentPath -split ";" -contains $Prefix) {
        $newPath = ($currentPath -split ";" | Where-Object { $_ -ne $Prefix }) -join ";"
        [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
        Write-Ok "Removed $Prefix from user PATH"
    }

    $taskName = "DocxerServe"
    $existing = Get-ScheduledTask -TaskName $taskName -ErrorAction SilentlyContinue
    if ($existing) {
        if (Confirm-Yield "Remove scheduled task '$taskName'?") {
            Stop-ScheduledTask -TaskName $taskName -ErrorAction SilentlyContinue
            Unregister-ScheduledTask -TaskName $taskName -Confirm:$false
            Write-Ok "Removed scheduled task '$taskName'"
        }
    }

    if ($configExists) {
        if (Confirm-Yield "Remove config directory $ConfigDir?") {
            Remove-Item -Path $ConfigDir -Recurse -Force
            Write-Ok "Removed $ConfigDir"
        } else {
            Write-Info "Keeping $ConfigDir"
        }
    }

    Write-Head "Uninstall complete"
}

# --- Main ---

try {
    if ($Uninstall) {
        Do-Uninstall
        exit 0
    }

    Write-Head "Docxer Installer"

    $arch = Detect-Arch
    Write-Info "Detected: windows_${arch}, user: ${env:USERNAME}"

    Check-Prereqs

    if ($FromSource) {
        $sourceDir = Build-FromSource
    } else {
        $sourceDir = Download-Prebuilt -Arch $arch
    }

    Write-Progress -Activity "Installing" -Status "Installing binaries" -PercentComplete 70
    $installed = Install-Binaries -SourceDir $sourceDir
    if ($installed) {
        Add-ToPath
    }

    Write-Progress -Activity "Installing" -Status "Configuring" -PercentComplete 85
    Install-Config

    Write-Progress -Activity "Installing" -Completed

    Write-Head "Install complete"
    Write-Ok "Binaries installed in $Prefix"
    Write-Ok "Added to user PATH"
    Write-Ok "Config in $ConfigDir"
    Write-Info "Run 'serve --help' to verify"
    Write-Info "Restart your terminal for PATH changes to take effect"

    Install-ScheduledTask

} catch {
    Write-Fail $_.Exception.Message
    exit 1
}
