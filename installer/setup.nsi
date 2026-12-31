Unicode True
!include "MUI2.nsh"
!include "x64.nsh"
!include "LogicLib.nsh"
Name "PrismRGB 2.1.0-beta.4"
OutFile "..\out\PrismRGB-Setup-2.1.0-beta.4-x64.exe"
InstallDir "$LOCALAPPDATA\Programs\PrismRGB"
RequestExecutionLevel user
SetCompressor /SOLID lzma
ShowInstDetails show
VIProductVersion "2.1.0.0"
VIAddVersionKey "ProductName" "PrismRGB"
VIAddVersionKey "ProductVersion" "2.1.0-beta.4"
VIAddVersionKey "FileDescription" "Installation de PrismRGB"
VIAddVersionKey "FileVersion" "2.1.0-beta.4"
VIAddVersionKey "LegalCopyright" "PrismRGB contributors"
!define MUI_ICON "..\frontend\public\favicon.ico"
!define MUI_UNICON "..\frontend\public\favicon.ico"
!define MUI_WELCOMEPAGE_TITLE "Installer PrismRGB 2.1.0-beta.4"
!define MUI_WELCOMEPAGE_TEXT "PrismRGB sera installé pour ta session Windows. Attends la fin de l’enregistrement avant de continuer. L’agent actif sera fermé et ses réglages seront repris si possible.$\r$\n$\r$\nSi OpenRGB est absent, WinGet installera OpenRGB et ses dépendances, dont Visual C++ et le pilote PawnIO. Une connexion Internet et une confirmation Windows peuvent être nécessaires.$\r$\n$\r$\nSi le démarrage rapide est actif, tu pourras revenir au démarrage différé."
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\PrismRGB.exe"
!define MUI_FINISHPAGE_RUN_TEXT "Ouvrir PrismRGB"
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "French"
; --prepare returns 10 only after stopping a running instance.
!define AGENT_STOPPED 10
Var prepareResult
Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_ICONSTOP "Windows x64 est nécessaire."
    Abort
  ${EndIf}
  StrCpy $INSTDIR "$LOCALAPPDATA\Programs\PrismRGB"
FunctionEnd
Section
  InitPluginsDir
  SetOutPath "$PLUGINSDIR"
  File "..\out\PrismRGB.exe"
  DetailPrint "Préparation et reprise des réglages…"
  ClearErrors
  ExecWait '"$PLUGINSDIR\PrismRGB.exe" --prepare' $prepareResult
  IfErrors failed
  ${If} $prepareResult != 0
  ${AndIf} $prepareResult != ${AGENT_STOPPED}
    Goto failed
  ${EndIf}
  SetOutPath "$INSTDIR"
  SetOverwrite on
  File "..\out\PrismRGB-UI.exe"
  File "..\out\PrismRGB.exe"
  File "..\NOTICES.txt"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortcut "$SMPROGRAMS\PrismRGB.lnk" "$INSTDIR\PrismRGB.exe"
  CreateShortcut "$DESKTOP\PrismRGB.lnk" "$INSTDIR\PrismRGB.exe"
  !define KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\PrismRGB"
  WriteRegStr HKCU "${KEY}" "DisplayName" "PrismRGB"
  WriteRegStr HKCU "${KEY}" "DisplayVersion" "2.1.0-beta.4"
  WriteRegStr HKCU "${KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKCU "${KEY}" "DisplayIcon" "$INSTDIR\PrismRGB.exe"
  WriteRegDWORD HKCU "${KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${KEY}" "NoRepair" 1
  DetailPrint "Détection et configuration d’OpenRGB…"
  ClearErrors
  ExecWait '"$INSTDIR\PrismRGB.exe" --configure' $0
  IfErrors failed
  StrCmp $0 0 +2
  Goto failed
  ; Interactive installs use the finish page. An in-app update must reopen the UI.
  IfSilent 0 done
  ClearErrors
  ${If} $prepareResult == ${AGENT_STOPPED}
    Exec '"$INSTDIR\PrismRGB.exe" --relaunch'
  ${Else}
    Exec '"$INSTDIR\PrismRGB.exe" --silent'
  ${EndIf}
  IfErrors launch_failed done
  launch_failed:
  MessageBox MB_ICONSTOP "Installation terminée. Windows n’a pas pu lancer PrismRGB. Ouvre-le depuis le menu Démarrer."
  SetErrorLevel 1
  Abort
  failed:
  MessageBox MB_ICONSTOP "Configuration interrompue. Vérifie que PrismRGB peut être fermé, puis relance l’installateur."
  SetErrorLevel 1
  Abort
  done:
SectionEnd
Section "Uninstall"
  SetOutPath "$TEMP"
  ClearErrors
  ExecWait '"$INSTDIR\PrismRGB.exe" --uninstall' $0
  IfErrors +3
  StrCmp $0 0 +2
  Abort
  Sleep 500
  Delete "$SMPROGRAMS\PrismRGB.lnk"
  Delete "$DESKTOP\PrismRGB.lnk"
  Delete "$INSTDIR\PrismRGB-UI.exe"
  Delete "$INSTDIR\PrismRGB.exe"
  Delete "$INSTDIR\NOTICES.txt"
  Delete "$INSTDIR\last-login.txt"
  Delete "$INSTDIR\crash.log"
  Delete "$INSTDIR\Uninstall.exe"
  DeleteRegKey HKCU "${KEY}"
  RMDir "$INSTDIR"
SectionEnd
