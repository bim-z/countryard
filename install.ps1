param([switch]$Gui)

$ErrorActionPreference = 'Stop'
$Repo = 'bim-z/countryard'
$Base = "https://github.com/$Repo/releases/latest/download"
$Arch = if ([Environment]::Is64BitOperatingSystem) { 'amd64' } else { '386' }
$BinDir = Join-Path $env:LOCALAPPDATA 'Programs\Countryard\bin'
New-Item -ItemType Directory -Force -Path $BinDir | Out-Null
$Tmp = Join-Path ([IO.Path]::GetTempPath()) ("countryard-" + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force -Path $Tmp | Out-Null

function Install-Asset([string]$Name, [string]$Binary) {
  $Url = "$Base/$Name-windows-$Arch.zip"
  $Zip = Join-Path $Tmp "$Name.zip"
  Invoke-WebRequest -Uri $Url -OutFile $Zip
  Expand-Archive -Path $Zip -DestinationPath $Tmp -Force
  Copy-Item -Path (Join-Path $Tmp $Binary) -Destination (Join-Path $BinDir $Binary) -Force
  Write-Host "Installed $(Join-Path $BinDir $Binary)"
}

try {
  Install-Asset 'countryard-cli' 'countryard.exe'
  if ($Gui) { Install-Asset 'countryard-gui' 'countryard-gui.exe' }
} finally {
  Remove-Item -Recurse -Force $Tmp
}

$UserPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if ($UserPath -notlike "*$BinDir*") {
  [Environment]::SetEnvironmentVariable('Path', "$UserPath;$BinDir", 'User')
  Write-Host "Added $BinDir to user PATH"
}
