[Setup]
AppName=PORTACE
AppVersion=1.2.0.0
AppPublisher=Rafli Anggoro IT Support
AppPublisherURL=https://raflianggoro.id
DefaultDirName={localappdata}\PORTACE
DefaultGroupName=PORTACE
DisableProgramGroupPage=yes
PrivilegesRequired=admin
OutputDir=.\setup
OutputBaseFilename=PORTACE_Setup
Compression=lzma
SolidCompression=yes
WizardStyle=modern

[Run]
Filename: "{app}\portace.exe"; Description: "{cm:LaunchProgram,PORTACE}"; Flags: nowait postinstall skipifsilent

[Files]
Source: "portace.exe"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\PORTACE"; Filename: "{app}\portace.exe"
; Opt-in shortcut for Start Menu

[Code]
// Installer handling logic can go here if needed.
