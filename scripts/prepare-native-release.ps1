param([Parameter(Mandatory=$true)][string]$Version,[switch]$SkipBuild,[string]$Executable,[string]$OutputDirectory)
$ErrorActionPreference='Stop'
$root=Split-Path -Parent $PSScriptRoot
if($Version -notmatch '^\d+\.\d+\.\d+$'){throw 'Version invalida'}
$source=Get-Content -LiteralPath (Join-Path $root 'internal/contract/version.go') -Raw
if($source -notmatch ('appVersion\s*=\s*"'+[regex]::Escape($Version)+'"')){throw 'Version no coincide con internal/contract/version.go'}
if(-not $Executable){$Executable=Join-Path $root 'bin\musica-nativa-gio.exe'}
$exe=[IO.Path]::GetFullPath($Executable)
if(-not $SkipBuild){
    & powershell.exe -NoProfile -ExecutionPolicy Bypass -File (Join-Path $PSScriptRoot 'build-native.ps1') -Output $exe
    if($LASTEXITCODE -ne 0){throw 'Compilacion nativa fallida'}
}
$folder=if($OutputDirectory){[IO.Path]::GetFullPath($OutputDirectory)}else{Join-Path $root "bin\native-releases\v$Version"}
if(!(Test-Path -LiteralPath $exe -PathType Leaf)){throw "No existe el ejecutable: $exe"}
if((Get-Item -LiteralPath $exe).VersionInfo.ProductVersion -notin @($Version,"$Version.0")){throw "Version PE incorrecta"}
if ((Test-Path -LiteralPath $folder) -and (Get-ChildItem -LiteralPath $folder -Force)){throw 'Ya existen artefactos para esa version; no se sobrescriben'}
New-Item -ItemType Directory -Force -Path $folder | Out-Null
$asset='musica-nativa-gio-windows-amd64.exe'
$setup="Musica-Nativa-Gio-Setup-v$Version.exe"
Copy-Item -LiteralPath $exe -Destination (Join-Path $folder $asset)
& powershell.exe -NoProfile -ExecutionPolicy Bypass -File (Join-Path $PSScriptRoot 'package-native.ps1') -SkipBuild -Executable $exe -OutputFile (Join-Path $folder $setup)
if($LASTEXITCODE -ne 0){throw 'Empaquetado nativo fallido'}
$lines=foreach($name in @($asset,$setup)){'{0}  {1}' -f (Get-FileHash -LiteralPath (Join-Path $folder $name)).Hash.ToLowerInvariant(),$name}
Set-Content -LiteralPath (Join-Path $folder 'SHA256SUMS-GIO') -Value $lines -Encoding ASCII
Get-ChildItem -LiteralPath $folder
Write-Output 'Artefactos nativos preparados localmente; no se ha publicado un release.'
