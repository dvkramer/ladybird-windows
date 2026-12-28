#define AppName "Ladybird Windows (unofficial)"
[Setup]
AppId=io.github.dvkramer.ladybird.windows
AppName={#AppName}
AppVersion={#AppVersion}
AppPublisher=Daniel Vincent Kramer (unofficial distribution)
AppPublisherURL=https://github.com/dvkramer/ladybird-windows
DefaultDirName={localappdata}\LadybirdWindowsDVK
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
OutputDir={#OutputDir}
OutputBaseFilename={#OutputName}
Compression=lzma2/max
SolidCompression=yes
UninstallDisplayIcon={app}\LadybirdWindows.exe
[Files]
Source: "{#PackageDir}\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs
[Icons]
Name: "{userprograms}\Ladybird Windows (unofficial)"; Filename: "{app}\LadybirdWindows.exe"
[Run]
Filename: "{app}\LadybirdWindows.exe"; Description: "Launch Ladybird Windows (unofficial)"; Flags: nowait postinstall skipifsilent
[UninstallDelete]
Type: filesandordirs; Name: "{app}\versions"
Type: files; Name: "{app}\current.txt"
Type: files; Name: "{app}\last-check.txt"
Type: files; Name: "{app}\update.log"
