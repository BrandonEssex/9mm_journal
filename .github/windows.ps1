# Tries install.ps1 on the files in dist, then on a download that was changed.
$ErrorActionPreference = 'Stop'
$env:FROM = "$pwd\dist"
Get-Content -Raw install.ps1 | Invoke-Expression
9mm fix the tap +kitchen
9mm --done tap
9mm +kitchen
$path = (Get-Item HKCU:\Environment).GetValue('Path', '', 'DoNotExpandEnvironmentNames')
if ($path -notlike '*Programs\9mm*') { throw "not on the PATH: $path" }
Add-Content dist\9mm_windows_amd64.zip 'x'
Remove-Item "$env:LOCALAPPDATA\Programs\9mm\9mm.exe"
try { Get-Content -Raw install.ps1 | Invoke-Expression; $bad = $true } catch { "$_" }
if ($bad -or (Test-Path "$env:LOCALAPPDATA\Programs\9mm\9mm.exe")) { throw 'installed a bad download' }
