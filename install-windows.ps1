$ErrorActionPreference = "Stop"

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$BinDir = Join-Path $HOME ".gemini\antigravity-cli\bin"
$SettingsFile = Join-Path $HOME ".gemini\antigravity-cli\settings.json"
$TargetGo = Join-Path $BinDir "agy-statusline.go"
$TargetBin = Join-Path $BinDir "agy-statusline.exe"
$TargetBinSlash = $TargetBin -replace '\\', '/'

New-Item -ItemType Directory -Force -Path $BinDir | Out-Null

$SrcGo = Join-Path $ScriptDir "agy-statusline.go"
$SrcBin = Join-Path $ScriptDir "agy-statusline.exe"

if ([System.IO.Path]::GetFullPath($SrcGo) -ine [System.IO.Path]::GetFullPath($TargetGo)) {
    Copy-Item -Force -Path $SrcGo -Destination $TargetGo
}

if (Test-Path $SrcBin) {
    if ([System.IO.Path]::GetFullPath($SrcBin) -ine [System.IO.Path]::GetFullPath($TargetBin)) {
        Copy-Item -Force -Path $SrcBin -Destination $TargetBin
    }
} else {
    Push-Location $BinDir
    try {
        if (-not (Test-Path "go.mod")) {
            go mod init agy-statusline | Out-Null
        }
        go build -trimpath -ldflags="-s -w" -o $TargetBin $TargetGo
    } finally {
        Pop-Location
    }
}

$pyCmd = Get-Command python -ErrorAction SilentlyContinue
if ($null -ne $pyCmd -and $pyCmd.Source -notlike "*\WindowsApps\*") {
    $pyScript = @'
import json
import os
import sys

settings_path, target_bin = sys.argv[1], sys.argv[2]
os.makedirs(os.path.dirname(settings_path), exist_ok=True)

data = {}
if os.path.exists(settings_path):
    with open(settings_path, "r", encoding="utf-8-sig") as f:
        content = f.read().strip()
        if content:
            data = json.loads(content)

data["statusLine"] = {
    "type": "command",
    "command": target_bin,
    "enabled": True,
    "stack_with_default": False,
}

with open(settings_path, "w", encoding="utf-8") as f:
    json.dump(data, f, indent=2, ensure_ascii=False)
    f.write("\n")

print(f"Updated {settings_path} successfully.")
'@
    $pyScript | & $pyCmd.Source - $SettingsFile $TargetBinSlash
} else {
    $SettingsDir = Split-Path -Parent $SettingsFile
    New-Item -ItemType Directory -Force -Path $SettingsDir | Out-Null

    if (Test-Path $SettingsFile) {
        $raw = [System.IO.File]::ReadAllText($SettingsFile, [System.Text.Encoding]::UTF8).Trim()
        if ($raw.Length -gt 0) {
            $data = $raw | ConvertFrom-Json
        } else {
            $data = [PSCustomObject]@{}
        }
    } else {
        $data = [PSCustomObject]@{}
    }

    $statusLineObj = [PSCustomObject]@{
        type               = "command"
        command            = $TargetBinSlash
        enabled            = $true
        stack_with_default = $false
    }

    $data | Add-Member -NotePropertyName "statusLine" -NotePropertyValue $statusLineObj -Force
    $jsonOut = ($data | ConvertTo-Json -Depth 10) + "`n"
    $utf8NoBom = New-Object System.Text.UTF8Encoding($false)
    [System.IO.File]::WriteAllText($SettingsFile, $jsonOut, $utf8NoBom)
    Write-Host "Updated $SettingsFile successfully."
}

Write-Host "Installed binary: $TargetBin"
Write-Host ""
Write-Host "Verification output:"
$sample = '{"model":{"id":"gemini-4-neon-medium","display_name":"Gemini 4 Neon (Medium)","effort":"medium"},"context_window":{"used_percentage":14.2,"context_window_size":1048576},"quota":{"gemini-5h":{"remaining_fraction":0.85},"gemini-weekly":{"remaining_fraction":0.93}},"cycle_mode":"auto","task_count":1,"terminal_width":120}'
$out = $sample | & $TargetBin
Write-Host $out
Write-Host ""
Write-Host "Done! Run '/statusline on' in agy or restart agy to apply."
