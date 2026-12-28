# Puts 9mm on a Windows machine, for you only. No admin: it goes in %LOCALAPPDATA%\Programs\9mm, or where BIN says, and
# that folder is added to your PATH.
& {
  $ErrorActionPreference = 'Stop'
  $ProgressPreference = 'SilentlyContinue'
  $from = if ($env:FROM) { $env:FROM } else { 'https://github.com/BrandonEssex/9mm_journal/releases/latest/download' }
  $bin = if ($env:BIN) { $env:BIN } else { Join-Path $env:LOCALAPPDATA 'Programs\9mm' }

  $cpu = if ('ARM64' -in $env:PROCESSOR_ARCHITECTURE, $env:PROCESSOR_ARCHITEW6432) { 'arm64' } else { 'amd64' }
  $file = "9mm_windows_$cpu.zip"
  $tmp = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid())
  New-Item -ItemType Directory $tmp | Out-Null
  try {
    foreach ($f in $file, 'checksums.txt') {
      if (Test-Path $from) { Copy-Item (Join-Path $from $f) $tmp }
      else { Invoke-WebRequest -UseBasicParsing "$from/$f" -OutFile (Join-Path $tmp $f) }
    }
    $want = Get-Content (Join-Path $tmp 'checksums.txt') | ForEach-Object { , ($_ -split '\s+') } |
      Where-Object { $_[1] -eq $file } | ForEach-Object { $_[0] }
    $got = (Get-FileHash -Algorithm SHA256 (Join-Path $tmp $file)).Hash
    if (-not $want -or $want -ne $got) { throw "9mm: the download doesn't match its checksum, so nothing was installed" }

    Expand-Archive (Join-Path $tmp $file) (Join-Path $tmp 'out')
    New-Item -ItemType Directory -Force $bin | Out-Null
    $exe = Join-Path $bin '9mm.exe'
    $had = Test-Path $exe
    try { Copy-Item -Force (Join-Path $tmp 'out\9mm.exe') $exe }
    catch { throw "9mm: couldn't write $exe. If 9mm is open, close it and try again. ($_)" }
  }
  finally { Remove-Item -Recurse -Force $tmp }
  & $exe --version

  # Your PATH is read and written as it stands, so entries like %USERPROFILE%\bin stay that way.
  $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
  $path = [string]$key.GetValue('Path', '', 'DoNotExpandEnvironmentNames')
  if ($bin -notin ($path -split ';')) {
    $key.SetValue('Path', (($path.TrimEnd(';'), $bin | Where-Object { $_ }) -join ';'), 'ExpandString')
    # Setting any variable this way tells open programs that something changed.
    [Environment]::SetEnvironmentVariable('9mm_installed', '1', 'User')
    [Environment]::SetEnvironmentVariable('9mm_installed', $null, 'User')
  }
  $key.Close()
  if ($bin -notin ($env:Path -split ';')) { $env:Path += ";$bin" }
  # The first time, open it, when there's a person at a terminal to see it.
  if (-not $had -and -not $env:CI -and -not [Console]::IsInputRedirected -and -not [Console]::IsOutputRedirected) { & $exe }
  'Type 9mm to open it.'
}
