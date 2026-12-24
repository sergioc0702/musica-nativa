param([Parameter(Mandatory=$true)][string]$Version)
$ErrorActionPreference='Stop'
if($Version -notmatch '^\d+\.\d+\.\d+$'){throw 'Version invalida'}
$root=Split-Path -Parent $PSScriptRoot
$editions=@(
    @{Folder="bin\releases\v$Version"; Exe='musica-nativa-windows-amd64.exe'; Setup="Musica-Nativa-Setup-v$Version.exe"; Manifest='SHA256SUMS'},
    @{Folder="bin\native-releases\v$Version"; Exe='musica-nativa-gio-windows-amd64.exe'; Setup="Musica-Nativa-Gio-Setup-v$Version.exe"; Manifest='SHA256SUMS-GIO'}
)
foreach($edition in $editions){
    $folder=Join-Path $root $edition.Folder
    $expected=@($edition.Exe,$edition.Setup,$edition.Manifest)
    $names=@(Get-ChildItem -LiteralPath $folder -File | Select-Object -ExpandProperty Name)
    if($names.Count -ne 3 -or @(Compare-Object $expected $names).Count -ne 0){throw "Activos incorrectos: $folder"}
    $manifest=@(Get-Content -LiteralPath (Join-Path $folder $edition.Manifest))
    if($manifest.Count -ne 2){throw 'Manifiesto incompleto'}
    foreach($name in @($edition.Exe,$edition.Setup)){
        $file=Join-Path $folder $name
        $item=Get-Item -LiteralPath $file
        if($item.Length -le 0){throw "Archivo vacio: $name"}
        $hash=(Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash.ToLowerInvariant()
        if(@($manifest | Where-Object {$_ -ceq "$hash  $name"}).Count -ne 1){throw "SHA-256 invalido: $name"}
        Write-Output "VERIFICADO $hash $name"
    }
    $exe=Get-Item -LiteralPath (Join-Path $folder $edition.Exe)
    if($exe.VersionInfo.ProductVersion -notin @($Version,"$Version.0")){throw "Version PE incorrecta: $($exe.VersionInfo.ProductVersion)"}
    if($exe.Name -eq 'musica-nativa-gio-windows-amd64.exe' -and $exe.Length -gt 150MB){throw 'El ejecutable Gio excede el limite del actualizador'}
}
# Extract the actual IExpress package, without executing it or touching a profile.
$native=Join-Path $root "bin\native-releases\v$Version"
$extract=Join-Path $env:RUNNER_TEMP ("mn-release-cab-"+[Guid]::NewGuid().ToString('N'))
if(-not $env:RUNNER_TEMP){throw 'RUNNER_TEMP requerido para esta comprobacion CI'}
New-Item -ItemType Directory -Path $extract | Out-Null
& (Join-Path $env:WINDIR 'System32\expand.exe') '-F:*' (Join-Path $native "Musica-Nativa-Gio-Setup-v$Version.exe") $extract
if($LASTEXITCODE -ne 0){throw 'No se pudo extraer el paquete Gio'}
$expectedFiles=@(
    @{Name='musica-nativa-gio.exe'; Source=(Join-Path $native 'musica-nativa-gio-windows-amd64.exe')},
    @{Name='install-native.ps1'; Source=(Join-Path $PSScriptRoot 'install-native.ps1')},
    @{Name='uninstall-native.ps1'; Source=(Join-Path $PSScriptRoot 'uninstall-native.ps1')}
)
foreach($entry in $expectedFiles){
    $file=Join-Path $extract $entry.Name
    if((Get-FileHash -LiteralPath $file).Hash -ne (Get-FileHash -LiteralPath $entry.Source).Hash){throw "Contenido del paquete incorrecto: $($entry.Name)"}
}
Write-Output 'Instalador Gio: contenido verificado sin ejecutarlo. Ambos manifiestos correctos.'
