; Trilium Clipboard Installer Script
!include "MUI2.nsh"
!include "LogicLib.nsh"

; General
Name "Trilium Clipboard Syncer"
OutFile "bin\trilium-clipboard-installer.exe"
Unicode True
RequestExecutionLevel admin
InstallDir "$PROGRAMFILES\Trilium Clipboard Syncer"

; UI Settings
!define MUI_ABORTWARNING

; Welcome page
!insertmacro MUI_PAGE_WELCOME

; License page (optional)
; !insertmacro MUI_PAGE_LICENSE "LICENSE"

; Directory page
!insertmacro MUI_PAGE_DIRECTORY

; Configuration page
Page custom ConfigPage ConfigPageLeave
!define MUI_PAGE_CUSTOMFUNCTION_SHOW ConfigPageShow

; Instfiles page
!insertmacro MUI_PAGE_INSTFILES

; Finish page
!define MUI_FINISHPAGE_RUN "$INSTDIR\trilium-clipboard.exe"
!define MUI_FINISHPAGE_RUN_TEXT "Launch Trilium Clipboard Syncer"
!insertmacro MUI_PAGE_FINISH

; Uninstaller pages
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

; Language files
!insertmacro MUI_LANGUAGE "English"

; Version Information
VIProductVersion "0.1.0.0"
VIAddVersionKey /LANG=${LANG_ENGLISH} "ProductName" "Trilium Clipboard Syncer"
VIAddVersionKey /LANG=${LANG_ENGLISH} "CompanyName" "Trilium Community"
VIAddVersionKey /LANG=${LANG_ENGLISH} "FileVersion" "0.1.0"
VIAddVersionKey /LANG=${LANG_ENGLISH} "FileDescription" "Trilium Clipboard Syncer Installer"
VIAddVersionKey /LANG=${LANG_ENGLISH} "LegalCopyright" "Copyright (C) 2025 Trilium Clipboard Developer"

; Variables for configuration
Var TriliumURL
Var APIToken
Var PollingInterval
Var DBFilePath

Section "Install"
  ; Set output path
  SetOutPath "$INSTDIR"
  
  ; Add files
  File "bin\trilium-clipboard-v0.1.0-windows-amd64.exe"
  File "trilium-clipboard-icon.ico"
  
  ; Rename the executable to a simpler name
  Rename "$INSTDIR\trilium-clipboard-v0.1.0-windows-amd64.exe" "$INSTDIR\trilium-clipboard.exe"
  
  ; Create config.ini with user inputs
  FileOpen $0 "$INSTDIR\config.ini" w
  FileWrite $0 "[trilium]$\r$\n"
  FileWrite $0 "url=$TriliumURL$\r$\n"
  FileWrite $0 "token=$APIToken$\r$\n"
  FileWrite $0 "$\r$\n"
  FileWrite $0 "[app]$\r$\n"
  FileWrite $0 "polling_interval_ms=$PollingInterval$\r$\n"
  FileWrite $0 "min_length=2$\r$\n"
  FileWrite $0 "db_file=$DBFilePath$\r$\n"
  FileWrite $0 "$\r$\n"
  FileWrite $0 "[log]$\r$\n"
  FileWrite $0 "level=info$\r$\n"
  FileClose $0
  
  ; Create start menu shortcut
  CreateDirectory "$SMPROGRAMS\Trilium Clipboard Syncer"
  CreateShortCut "$SMPROGRAMS\Trilium Clipboard Syncer\Trilium Clipboard Syncer.lnk" "$INSTDIR\trilium-clipboard.exe"
  CreateShortCut "$SMPROGRAMS\Trilium Clipboard Syncer\Uninstall.lnk" "$INSTDIR\uninstall.exe"
  
  ; Create desktop shortcut
  CreateShortCut "$DESKTOP\Trilium Clipboard Syncer.lnk" "$INSTDIR\trilium-clipboard.exe"
  
  ; Write uninstall information to the registry
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\TriliumClipboardSyncer" \
                   "DisplayName" "Trilium Clipboard Syncer"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\TriliumClipboardSyncer" \
                   "UninstallString" "$\"$INSTDIR\uninstall.exe$\""
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\TriliumClipboardSyncer" \
                   "DisplayIcon" "$INSTDIR\trilium-clipboard-icon.ico"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\TriliumClipboardSyncer" \
                   "Publisher" "Trilium Community"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\TriliumClipboardSyncer" \
                   "DisplayVersion" "0.1.0"
  WriteRegDWORD HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\TriliumClipboardSyncer" \
                     "NoModify" 1
  WriteRegDWORD HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\TriliumClipboardSyncer" \
                     "NoRepair" 1
  
  ; Write uninstaller
  WriteUninstaller "$INSTDIR\uninstall.exe"
  
  ; Register application
  WriteRegStr HKLM "SOFTWARE\TriliumClipboard" "Install_Dir" "$INSTDIR"
SectionEnd

Section "Uninstall"
  ; Remove files
  Delete "$INSTDIR\trilium-clipboard.exe"
  Delete "$INSTDIR\trilium-clipboard-icon.ico"
  Delete "$INSTDIR\config.ini"
  Delete "$INSTDIR\uninstall.exe"
  Delete "$INSTDIR\history.db"
  
  ; Remove shortcuts
  Delete "$SMPROGRAMS\Trilium Clipboard Syncer\Trilium Clipboard Syncer.lnk"
  Delete "$SMPROGRAMS\Trilium Clipboard Syncer\Uninstall.lnk"
  RMDir "$SMPROGRAMS\Trilium Clipboard Syncer"
  Delete "$DESKTOP\Trilium Clipboard Syncer.lnk"
  
  ; Remove directories
  RMDir "$INSTDIR"
  
  ; Remove registry keys
  DeleteRegKey HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\TriliumClipboardSyncer"
  DeleteRegKey HKLM "SOFTWARE\TriliumClipboard"
SectionEnd

; Custom configuration page functions
Function ConfigPage
  !insertmacro MUI_HEADER_TEXT "Configure Trilium Clipboard Syncer" "Please enter your Trilium server information and configuration"
  
  ; Create controls for user input
  ; Trilium URL
  nsDialogs::Create 1018
  Pop $0
  ${If} $0 == error
    Abort
  ${EndIf}
  
  ${NSD_CreateLabel} 0 0 100% 12u "Trilium ETAPI URL:"
  Pop $0
  
  ${NSD_CreateText} 0 12u 100% 12u "http://127.0.0.1:8080/etapi"
  Pop $TriliumURL
  nsDialogs::SetUserData $TriliumURL $TriliumURL
  
  ${NSD_CreateLabel} 0 30u 100% 12u "ETAPI Token:"
  Pop $0
  
  ${NSD_CreateText} 0 42u 100% 12u ""
  Pop $APIToken
  nsDialogs::SetUserData $APIToken $APIToken
  
  ${NSD_CreateLabel} 0 60u 100% 12u "Polling Interval (ms):"
  Pop $0
  
  ${NSD_CreateText} 0 72u 100% 12u "2000"
  Pop $PollingInterval
  nsDialogs::SetUserData $PollingInterval $PollingInterval
  
  ${NSD_CreateLabel} 0 90u 100% 12u "Database File Path:"
  Pop $0
  
  ${NSD_CreateText} 0 102u 100% 12u "$APPDATA\TriliumClipboard\history.db"
  Pop $DBFilePath
  nsDialogs::SetUserData $DBFilePath $DBFilePath
  
  ; Set default values if variables are empty
  ${If} $TriliumURL == ""
    StrCpy $TriliumURL "http://127.0.0.1:8080/etapi"
  ${EndIf}
  
  ${If} $PollingInterval == ""
    StrCpy $PollingInterval "2000"
  ${EndIf}
  
  ${If} $DBFilePath == ""
    StrCpy $DBFilePath "$APPDATA\TriliumClipboard\history.db"
  ${EndIf}
  
  nsDialogs::Show
FunctionEnd

Function ConfigPageShow
  ; Update fields with current values
  ${NSD_SetText} $TriliumURL $TriliumURL
  ${NSD_SetText} $APIToken $APIToken
  ${NSD_SetText} $PollingInterval $PollingInterval
  ${NSD_SetText} $DBFilePath $DBFilePath
FunctionEnd

Function ConfigPageLeave
  ; Get values from dialog controls
  ${NSD_GetText} $TriliumURL $TriliumURL
  ${NSD_GetText} $APIToken $APIToken
  ${NSD_GetText} $PollingInterval $PollingInterval
  ${NSD_GetText} $DBFilePath $DBFilePath
  
  ; Validate inputs
  ${If} $TriliumURL == ""
    MessageBox MB_ICONEXCLAMATION|MB_OK "Please enter Trilium ETAPI URL."
    Abort
  ${EndIf}
  
  ${If} $APIToken == ""
    MessageBox MB_ICONEXCLAMATION|MB_OK "Please enter ETAPI Token."
    Abort
  ${EndIf}
FunctionEnd