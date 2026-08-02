param(
  [string]$Version = $env:REPORELAY_VERSION,
  [string]$InstallDir = $(if ($env:REPORELAY_INSTALL_DIR) { $env:REPORELAY_INSTALL_DIR } else { "$env:LOCALAPPDATA\RepoRelay\bin" }),
  [switch]$Uninstall
)

$ErrorActionPreference = "Stop"
$target = Join-Path $InstallDir "reporelay.exe"
if ($Uninstall) {
  if (Test-Path $target) { Remove-Item $target -Force; Write-Host "Removed $target" }
  else { Write-Host "RepoRelay is not installed at $target" }
  exit 0
}
if (-not $Version) {
  $release = Invoke-RestMethod "https://api.github.com/repos/randy72yt/reporelay/releases/latest"
  $Version = $release.tag_name.TrimStart("v")
}
$arch = if ([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture -eq "Arm64") { "arm64" } else { "amd64" }
$asset = "reporelay_${Version}_windows_${arch}.zip"
$base = "https://github.com/randy72yt/reporelay/releases/download/v${Version}"
$tmp = Join-Path ([System.IO.Path]::GetTempPath()) ("reporelay-" + [guid]::NewGuid())
New-Item -ItemType Directory -Path $tmp | Out-Null
try {
  Invoke-WebRequest "$base/$asset" -OutFile (Join-Path $tmp $asset)
  Invoke-WebRequest "$base/checksums.txt" -OutFile (Join-Path $tmp "checksums.txt")
  $line = Get-Content (Join-Path $tmp "checksums.txt") | Where-Object { $_ -match [regex]::Escape($asset) }
  if (-not $line) { throw "Checksum not found for $asset" }
  $expected = ($line -split '\s+')[0]
  $actual = (Get-FileHash (Join-Path $tmp $asset) -Algorithm SHA256).Hash.ToLower()
  if ($actual -ne $expected.ToLower()) { throw "Checksum verification failed" }
  Expand-Archive (Join-Path $tmp $asset) -DestinationPath $tmp
  New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
  Copy-Item (Join-Path $tmp "reporelay_${Version}_windows_${arch}\reporelay.exe") $target -Force
  Write-Host "Installed RepoRelay $Version to $target"
} finally {
  Remove-Item $tmp -Recurse -Force -ErrorAction SilentlyContinue
}
