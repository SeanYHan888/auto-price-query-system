; Inno Setup Script for Auto Price Query System

[Setup]
AppName=Auto Price Query System
AppVersion=1.0.0
AppPublisher=Your Company Name
DefaultDirName={pf}\AutoPriceQuery
DefaultGroupName=Auto Price Query
UninstallDisplayIcon={app}\auto-price-query.exe
Compression=lzma2
SolidCompression=yes
OutputDir=dist
OutputBaseFilename=AutoPriceQuerySetup

[Files]
Source: "dist\auto-price-query.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: ".env.example"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\Auto Price Query"; Filename: "{app}\auto-price-query.exe"
Name: "{group}\Uninstall Auto Price Query"; Filename: "{uninstallexe}"
Name: "{commondesktop}\Auto Price Query"; Filename: "{app}\auto-price-query.exe"; Tasks: desktopicon

[Tasks]
Name: "desktopicon"; Description: "Create a desktop icon"; GroupDescription: "Additional icons:"

[Run]
Filename: "{app}\auto-price-query.exe"; Description: "Launch Auto Price Query"; Flags: nowait postinstall skipifsilent

[UninstallDelete]
Type: files; Name: "{app}\*.xlsx"
Type: dirsandfiles; Name: "{app}\temp"