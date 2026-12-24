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
if(-not $env:RUNNER_TEMP){throw 'RUNNER_TEMP requerido para esta comprobacion CI'}
$extract=Join-Path $env:RUNNER_TEMP ("mn-release-cab-"+[Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $extract | Out-Null
# IExpress produces a PE self-extractor with an embedded Cabinet. Expand.exe
# recognizes a standalone CAB, not the PE wrapper. Find and validate CFHEADER.
$setup=Join-Path $native "Musica-Nativa-Gio-Setup-v$Version.exe"
$bytes=[IO.File]::ReadAllBytes($setup)
$ascii=[Text.Encoding]::ASCII.GetString($bytes)
$candidates=@()
for($i=$ascii.IndexOf('MSCF',[StringComparison]::Ordinal); $i -ge 0; $i=$ascii.IndexOf('MSCF',$i+4,[StringComparison]::Ordinal)){
    if($i -gt $bytes.Length-36){continue}
    $size=[BitConverter]::ToUInt32($bytes,$i+8)
    $filesOffset=[BitConverter]::ToUInt32($bytes,$i+16)
    $folders=[BitConverter]::ToUInt16($bytes,$i+26)
    $filesCount=[BitConverter]::ToUInt16($bytes,$i+28)
    if($size -lt 36 -or $size -gt ($bytes.Length-$i) -or $filesOffset -lt 36 -or $filesOffset -ge $size){continue}
    if($bytes[$i+24] -ne 3 -or $bytes[$i+25] -ne 1 -or $folders -lt 1 -or $filesCount -ne 3){continue}
    if([BitConverter]::ToUInt32($bytes,$i+4) -ne 0 -or [BitConverter]::ToUInt32($bytes,$i+12) -ne 0 -or [BitConverter]::ToUInt32($bytes,$i+20) -ne 0){continue}
    $candidates+=@{Offset=$i;Size=$size}
}
if($candidates.Count -ne 1){throw "Se esperaba un Cabinet valido con tres archivos; hallados $($candidates.Count)"}
$cab="$extract.cab"
$stream=[IO.File]::Open($cab,[IO.FileMode]::CreateNew,[IO.FileAccess]::Write)
try{$stream.Write($bytes,[int]$candidates[0].Offset,[int]$candidates[0].Size)}finally{$stream.Dispose()}
& (Join-Path $env:WINDIR 'System32\expand.exe') '-F:*' $cab $extract
if($LASTEXITCODE -ne 0){throw 'No se pudo extraer el Cabinet Gio'}
$expectedFiles=@(
    @{Name='musica-nativa-gio.exe'; Source=(Join-Path $native 'musica-nativa-gio-windows-amd64.exe')},
    @{Name='install-native.ps1'; Source=(Join-Path $PSScriptRoot 'install-native.ps1')},
    @{Name='uninstall-native.ps1'; Source=(Join-Path $PSScriptRoot 'uninstall-native.ps1')}
)
$actual=@(Get-ChildItem -LiteralPath $extract -File | Select-Object -ExpandProperty Name)
if($actual.Count -ne 3 -or @(Compare-Object @($expectedFiles | ForEach-Object Name) $actual).Count -ne 0){throw 'Contenido inesperado en Cabinet Gio'}
foreach($entry in $expectedFiles){
    $file=Join-Path $extract $entry.Name
    if((Get-FileHash -LiteralPath $file).Hash -ne (Get-FileHash -LiteralPath $entry.Source).Hash){throw "Contenido del paquete incorrecto: $($entry.Name)"}
}
Write-Output 'Instalador Gio: contenido verificado sin ejecutarlo. Ambos manifiestos correctos.'
