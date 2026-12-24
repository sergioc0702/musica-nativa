param([string]$TestRoot,[switch]$NoNotice)
$ErrorActionPreference='Stop'
if ($TestRoot) {
    $test=[IO.Path]::GetFullPath($TestRoot).TrimEnd('\')
    $temp=[IO.Path]::GetFullPath($env:TEMP).TrimEnd('\')
    if (([IO.Path]::GetDirectoryName($test) -ine $temp) -or -not ([IO.Path]::GetFileName($test).StartsWith('MusicaNativaGio-Test-', [StringComparison]::Ordinal))) {throw 'TestRoot no valido'}
    $expected=Join-Path $test 'install'
} else {$expected=Join-Path $env:LOCALAPPDATA 'Programs\Musica Nativa Gio'}
$root=[IO.Path]::GetFullPath($PSScriptRoot).TrimEnd('\')
if ($root -ine [IO.Path]::GetFullPath($expected).TrimEnd('\')) {throw 'Ruta de desinstalacion Gio incorrecta.'}
function Assert-NotLink([string]$path) {
    if ((Test-Path -LiteralPath $path) -and ((Get-Item -LiteralPath $path -Force).Attributes -band [IO.FileAttributes]::ReparsePoint)) {throw "No se admite ruta enlazada: $path"}
}
Assert-NotLink ([IO.Path]::GetDirectoryName($root))
Assert-NotLink $root
$marker=Join-Path $root 'native-install.marker'
Assert-NotLink $marker
if (-not (Test-Path -LiteralPath $marker -PathType Leaf) -or [IO.File]::ReadAllText($marker) -cne ('MusicaNativaGio-v1'+[char]10)){throw 'Instalacion Gio no identificada.'}
# Solo archivos declarados; cualquier respaldo del actualizador se conserva.
$owned=@('musica-nativa-gio.exe','uninstall-native.ps1','native-install.marker')
foreach ($name in $owned){Assert-NotLink (Join-Path $root $name)}
foreach ($name in $owned | Where-Object {$_ -ne 'native-install.marker'}){$file=Join-Path $root $name;if(Test-Path -LiteralPath $file -PathType Leaf){Remove-Item -LiteralPath $file -Force}}
if (-not (Get-ChildItem -LiteralPath $root -Force | Where-Object {$_.Name -ne 'native-install.marker'})){Remove-Item -LiteralPath $marker -Force;Remove-Item -LiteralPath $root}
if (-not $TestRoot) {
    $menu=Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs\Musica Nativa Gio'
    Assert-NotLink $menu
    $shortcut=Join-Path $menu 'Musica Nativa Gio.lnk'
    Assert-NotLink $shortcut
    if(Test-Path -LiteralPath $shortcut -PathType Leaf){Remove-Item -LiteralPath $shortcut -Force}
    if ((Test-Path -LiteralPath $menu) -and -not (Get-ChildItem -LiteralPath $menu -Force)){Remove-Item -LiteralPath $menu}
    $key='HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\MusicaNativaGio'
    if (Test-Path -LiteralPath $key){Remove-Item -LiteralPath $key -Force}
    if (-not $NoNotice){Add-Type -AssemblyName System.Windows.Forms;[Windows.Forms.MessageBox]::Show('Musica Nativa Gio desinstalada. Biblioteca y respaldos conservados.','Musica Nativa Gio') | Out-Null}
}
Write-Output 'Desinstalacion Gio completa. Biblioteca conservada.'
