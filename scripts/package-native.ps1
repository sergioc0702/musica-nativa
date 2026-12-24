param([switch]$SkipBuild,[string]$Executable,[string]$OutputFile)
$ErrorActionPreference='Stop'
$root=Split-Path -Parent $PSScriptRoot
if (-not $Executable) {$Executable=Join-Path $root 'bin\musica-nativa-gio.exe'}
if (-not $OutputFile) {$OutputFile=Join-Path $root ('bin\Musica-Nativa-Gio-Setup-'+(Get-Date -Format 'yyyyMMdd-HHmmss')+'.exe')}
if (-not $SkipBuild) {
    & powershell.exe -NoProfile -ExecutionPolicy Bypass -File (Join-Path $PSScriptRoot 'build-native.ps1')
    if($LASTEXITCODE -ne 0){throw 'Compilacion Gio fallida.'}
}
if (-not (Test-Path -LiteralPath $Executable -PathType Leaf)){throw 'No se encontro ejecutable Gio.'}
$iexpress=Join-Path $env:WINDIR 'System32\iexpress.exe'
if(-not (Test-Path -LiteralPath $iexpress -PathType Leaf)){throw 'IExpress no disponible.'}
$output=[IO.Path]::GetFullPath($OutputFile)
if (Test-Path -LiteralPath $output){throw 'El instalador de destino ya existe.'}
New-Item -ItemType Directory -Path ([IO.Path]::GetDirectoryName($output)) -Force | Out-Null
$stage=Join-Path $env:TEMP ('MusicaNativaGio-Setup-'+[Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $stage | Out-Null
$ok=$false
try {
    Copy-Item -LiteralPath $Executable -Destination (Join-Path $stage 'musica-nativa-gio.exe')
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'install-native.ps1') -Destination $stage
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'uninstall-native.ps1') -Destination $stage
    $sed=@"
[Version]
Class=IEXPRESS
SEDVersion=3
[Options]
PackagePurpose=InstallApp
ShowInstallProgramWindow=0
HideExtractAnimation=1
UseLongFileName=1
InsideCompressed=1
CAB_FixedSize=0
CAB_ResvCodeSigning=0
RebootMode=N
InstallPrompt=
DisplayLicense=
FinishMessage=
TargetName=%TargetName%
FriendlyName=%FriendlyName%
AppLaunched=%AppLaunched%
PostInstallCmd=<None>
AdminQuietInstCmd=
UserQuietInstCmd=
SourceFiles=SourceFiles
[Strings]
FILE0="musica-nativa-gio.exe"
FILE1="install-native.ps1"
FILE2="uninstall-native.ps1"
TargetName=$output
FriendlyName=Musica Nativa Gio
AppLaunched=cmd.exe /c powershell.exe -NoProfile -ExecutionPolicy Bypass -File install-native.ps1
[SourceFiles]
SourceFiles0=$stage\
[SourceFiles0]
%FILE0%=
%FILE1%=
%FILE2%=
"@
    Set-Content -LiteralPath (Join-Path $stage 'package.sed') -Value $sed -Encoding ASCII
    $process=Start-Process -FilePath $iexpress -ArgumentList '/N /Q /M package.sed' -WorkingDirectory $stage -WindowStyle Hidden -Wait -PassThru
    if ($process.ExitCode -ne 0 -or -not (Test-Path -LiteralPath $output -PathType Leaf)){throw "IExpress fallo: $($process.ExitCode)"}
    $ok=$true
    Get-Item -LiteralPath $output | Select-Object FullName,Length
    Get-FileHash -LiteralPath $output
} finally {
    if ($ok) {
        foreach($name in @('musica-nativa-gio.exe','install-native.ps1','uninstall-native.ps1','package.sed')){
            $file=Join-Path $stage $name;if(Test-Path -LiteralPath $file -PathType Leaf){Remove-Item -LiteralPath $file -Force}
        }
        if (-not (Get-ChildItem -LiteralPath $stage -Force)){Remove-Item -LiteralPath $stage}
    } else {Write-Warning "Se conserva staging: $stage"}
}
