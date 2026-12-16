$ErrorActionPreference = "Stop"
Add-Type -AssemblyName System.Security
Add-Type -AssemblyName System.Windows.Forms
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$data = Join-Path $env:LOCALAPPDATA "OmniVault"
New-Item -ItemType Directory -Force -Path $data | Out-Null
$secretFile = Join-Path $data "passphrase.bin"
if (Test-Path $secretFile) {
  $protected = [Convert]::FromBase64String((Get-Content $secretFile -Raw).Trim())
  $plain = [System.Security.Cryptography.ProtectedData]::Unprotect($protected, $null, 'CurrentUser')
  $passphrase = [Text.Encoding]::UTF8.GetString($plain)
} else {
  $secure = Read-Host -AsSecureString "Choose a vault passphrase (8+ characters, memorise it)"
  $bstr = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($secure)
  $passphrase = [Runtime.InteropServices.Marshal]::PtrToStringAuto($bstr)
  [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($bstr)
  if ($passphrase.Length -lt 8) { [Windows.Forms.MessageBox]::Show("Passphrase must be 8+ characters.") | Out-Null; exit 1 }
  $bytes = [Text.Encoding]::UTF8.GetBytes($passphrase)
  $protected = [System.Security.Cryptography.ProtectedData]::Protect($bytes, $null, 'CurrentUser')
  Set-Content -Path $secretFile -Value ([Convert]::ToBase64String($protected)) -NoNewline
}
$running = Get-NetTCPConnection -LocalPort 8088 -State Listen -ErrorAction SilentlyContinue
if (-not $running) {
  $env:OMNIVAULT_PASSPHRASE = $passphrase
  Start-Process -FilePath (Join-Path $root "omnivault.exe") -ArgumentList @("-port","8088","-data",(Join-Path $data "shards"),"-index",(Join-Path $data "index.json"),"-ui",(Join-Path $root "web")) -WorkingDirectory $root -WindowStyle Hidden
  Start-Sleep -Seconds 3
}
$pin = "unknown"
$first = Join-Path $data "first-run.json"
if (Test-Path $first) { try { $pin = (Get-Content $first -Raw | ConvertFrom-Json).pin } catch {} }
Start-Process "http://127.0.0.1:8088"
[Windows.Forms.MessageBox]::Show("OmniVault is running at http://127.0.0.1:8088`n`nVault PIN: $pin`n`nThe PIN is stored locally in $first. Your passphrase is protected with Windows DPAPI.", "OmniVault") | Out-Null
