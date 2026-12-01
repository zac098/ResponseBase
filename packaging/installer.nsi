Unicode true
!include "MUI2.nsh"
!include "nsDialogs.nsh"
!include "LogicLib.nsh"
Name "ResponseBase"
OutFile "../dist/ResponseBase-Instalador-x64.exe"
InstallDir "$LOCALAPPDATA\Programs\ResponseBase"
RequestExecutionLevel user
SetCompressor /SOLID lzma
Var ServerEdit
Var ServerURL
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_LICENSE "../terms/TERMS_OF_USE.txt"
Page custom ServerPage SaveServer
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "PortugueseBR"
Function ServerPage
  !insertmacro MUI_HEADER_TEXT "Servidor do departamento" "Configure a conexão para este computador."
  nsDialogs::Create 1018
  Pop $0
  ${NSD_CreateLabel} 0 8u 100% 38u "Informe o endereço HTTPS do servidor compartilhado. Deixe o campo vazio para executar o piloto local neste computador."
  Pop $0
  ${NSD_CreateText} 0 55u 100% 14u "$ServerURL"
  Pop $ServerEdit
  nsDialogs::Show
FunctionEnd
Function SaveServer
  ${NSD_GetText} $ServerEdit $ServerURL
  ${If} $ServerURL != ""
    StrCpy $0 $ServerURL 8
    ${If} $0 != "https://"
      MessageBox MB_OK "Informe um endereço iniciado por https://"
      Abort
    ${EndIf}
  ${EndIf}
FunctionEnd
Section
  SetOutPath "$INSTDIR"
  File "../dist/ResponseBase.exe"
  File "../README.md"
  File "../terms/TERMS_OF_USE.txt"
  FileOpen $0 "$INSTDIR\servidor.txt" w
  FileWrite $0 "$ServerURL"
  FileClose $0
  WriteUninstaller "$INSTDIR\Desinstalar.exe"
  CreateShortcut "$SMPROGRAMS\ResponseBase.lnk" "$INSTDIR\ResponseBase.exe"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\ResponseBase" "DisplayName" "ResponseBase"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\ResponseBase" "UninstallString" '"$INSTDIR\Desinstalar.exe"'
SectionEnd
Section "Uninstall"
  Delete "$SMPROGRAMS\ResponseBase.lnk"
  Delete "$INSTDIR\ResponseBase.exe"
  Delete "$INSTDIR\README.md"
  Delete "$INSTDIR\TERMS_OF_USE.txt"
  Delete "$INSTDIR\servidor.txt"
  Delete "$INSTDIR\Desinstalar.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\ResponseBase"
SectionEnd
