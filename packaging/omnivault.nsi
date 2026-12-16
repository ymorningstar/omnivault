Unicode true
Name "OmniVault"
OutFile "OmniVault-Setup.exe"
InstallDir "$LOCALAPPDATA\Programs\OmniVault"
RequestExecutionLevel user
Page directory
Page instfiles
Section "Install"
  SetOutPath "$INSTDIR"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  File "omnivault.exe"
  File "launch.ps1"
  SetOutPath "$INSTDIR\web"
  File /r "web\*.*"
  CreateDirectory "$SMPROGRAMS\OmniVault"
  CreateShortcut "$SMPROGRAMS\OmniVault\OmniVault.lnk" "powershell.exe" '-NoProfile -ExecutionPolicy Bypass -WindowStyle Hidden -File "$INSTDIR\launch.ps1"' "$INSTDIR\omnivault.exe"
  CreateShortcut "$INSTDIR\Uninstall.lnk" "$INSTDIR\Uninstall.exe"
  CreateShortcut "$DESKTOP\OmniVault.lnk" "powershell.exe" '-NoProfile -ExecutionPolicy Bypass -WindowStyle Hidden -File "$INSTDIR\launch.ps1"' "$INSTDIR\omnivault.exe"
SectionEnd
Section "Uninstall"
  Delete "$DESKTOP\OmniVault.lnk"
  RMDir /r "$SMPROGRAMS\OmniVault"
  RMDir /r "$INSTDIR"
SectionEnd
