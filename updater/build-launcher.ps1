param([Parameter(Mandatory)][string]$OutDir)
$ErrorActionPreference='Stop'
$key=Join-Path $PSScriptRoot 'public.pem'
if (!(Select-String -Path $key -Pattern '^-----BEGIN PUBLIC KEY-----$' -Quiet)) { throw 'Public signing key has not been configured' }
Push-Location $PSScriptRoot
try { $env:GOOS='windows'; $env:GOARCH='amd64'; $env:CGO_ENABLED='0'; & go build -buildvcs=false -trimpath -ldflags '-s -w -H=windowsgui' -o "$OutDir/LadybirdWindows.exe" .; if ($LASTEXITCODE -ne 0) { throw 'Launcher compilation failed' } } finally { Pop-Location }
