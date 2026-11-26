# One-line installer for agent-init on Windows.
#
#   irm https://raw.githubusercontent.com/moods445/agent-init/main/install.ps1 | iex
#
# Environment variables:
#   AGENT_INIT_VERSION      release tag to install (default: latest)
#   AGENT_INIT_INSTALL_DIR  install directory (default: $HOME\.local\bin)

$ErrorActionPreference = "Stop"

$Repo = "moods445/agent-init"
$Bin = "agent-init"
$Version = if ($env:AGENT_INIT_VERSION) { $env:AGENT_INIT_VERSION } else { "latest" }
$InstallDir = if ($env:AGENT_INIT_INSTALL_DIR) { $env:AGENT_INIT_INSTALL_DIR } else { Join-Path $HOME ".local\bin" }

function Get-Arch {
    switch ($env:PROCESSOR_ARCHITECTURE) {
        "AMD64" { return "amd64" }
        "ARM64" { return "arm64" }
        default { throw "unsupported architecture: $env:PROCESSOR_ARCHITECTURE" }
    }
}

$arch = Get-Arch
if ($Version -eq "latest") {
    $url = "https://github.com/$Repo/releases/latest/download/${Bin}_windows_${arch}.zip"
} else {
    $url = "https://github.com/$Repo/releases/download/$Version/${Bin}_windows_${arch}.zip"
}

$tmp = Join-Path ([System.IO.Path]::GetTempPath()) ("agent-init-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $tmp -Force | Out-Null
try {
    Write-Host "Downloading $url"
    Invoke-WebRequest -Uri $url -OutFile (Join-Path $tmp "$Bin.zip") -UseBasicParsing

    Expand-Archive -Path (Join-Path $tmp "$Bin.zip") -DestinationPath $tmp -Force
    if (-not (Test-Path (Join-Path $tmp "$Bin.exe"))) {
        throw "release archive does not contain $Bin.exe"
    }

    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    Copy-Item (Join-Path $tmp "$Bin.exe") (Join-Path $InstallDir "$Bin.exe") -Force
} finally {
    Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}

$exe = Join-Path $InstallDir "$Bin.exe"
Write-Host ""
Write-Host "Installed: $exe"
if (($env:Path -split ";") -notcontains $InstallDir) {
    Write-Host "Add it to your PATH (then open a new terminal):"
    Write-Host "  setx PATH `"$InstallDir;%PATH%`""
}
& $exe --version 2>$null
