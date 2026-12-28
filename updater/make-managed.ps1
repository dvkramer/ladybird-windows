param([Parameter(Mandatory)][string]$PackageDir,[Parameter(Mandatory)][string]$Version,[Parameter(Mandatory)][string]$OutDir,[Parameter(Mandatory)][string]$InnoSetupCompiler)
$ErrorActionPreference='Stop'
if ($Version -notmatch '^\d+\.\d+\.\d+$') { throw 'Only upstream alpha release tags go into the managed update channel' }
$root=Join-Path $OutDir 'managed-staging'
New-Item -ItemType Directory -Force (Join-Path $root 'versions') | Out-Null
Copy-Item -Recurse $PackageDir (Join-Path $root "versions/$Version")
Set-Content -Encoding ascii (Join-Path $root 'current.txt') $Version
& (Join-Path $PSScriptRoot 'build-launcher.ps1') -OutDir $root
& $InnoSetupCompiler /Qp "/DPackageDir=$root" "/DAppVersion=$Version" "/DOutputDir=$OutDir" '/DOutputName=ladybird-windows-setup' (Join-Path $PSScriptRoot 'managed.iss')
if ($LASTEXITCODE -ne 0) { throw 'Managed installer build failed' }
