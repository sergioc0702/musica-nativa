param([string]$TestRoot,[switch]$NoNotice)
$ErrorActionPreference='Stop'
$source=Join-Path $PSScriptRoot 'musica-nativa-gio.exe'
$sourceUninstall=Join-Path $PSScriptRoot 'uninstall-native.ps1'
$markerText='MusicaNativaGio-v1'+[char]10
if ($TestRoot) {
    $test=[IO.Path]::GetFullPath($TestRoot).TrimEnd('\')
    $temp=[IO.Path]::GetFullPath($env:TEMP).TrimEnd('\')
    if (([IO.Path]::GetDirectoryName($test) -ine $temp) -or -not ([IO.Path]::GetFileName($test).StartsWith('MusicaNativaGio-Test-', [StringComparison]::Ordinal))) {throw 'TestRoot debe ser temporal MusicaNativaGio-Test-*'}
    $installRoot=Join-Path $test 'install'
} else {$installRoot=Join-Path $env:LOCALAPPDATA 'Programs\Musica Nativa Gio'}
function Assert-NotLink([string]$path) {
    if ((Test-Path -LiteralPath $path) -and ((Get-Item -LiteralPath $path -Force).Attributes -band [IO.FileAttributes]::ReparsePoint)) {throw "No se admite ruta enlazada: $path"}
}
Assert-NotLink ([IO.Path]::GetDirectoryName($installRoot))
Assert-NotLink $installRoot
if (-not (Test-Path -LiteralPath $source -PathType Leaf) -or -not (Test-Path -LiteralPath $sourceUninstall -PathType Leaf)) {throw 'Paquete incompleto.'}
Assert-NotLink $source
Assert-NotLink $sourceUninstall
New-Item -ItemType Directory -Force -Path $installRoot | Out-Null
Assert-NotLink $installRoot
$marker=Join-Path $installRoot 'native-install.marker'
Assert-NotLink $marker
if ((Get-ChildItem -LiteralPath $installRoot -Force).Count -gt 0 -and ((-not (Test-Path -LiteralPath $marker -PathType Leaf)) -or ([IO.File]::ReadAllText($marker) -cne $markerText))) {throw 'Carpeta no identificada; no se modifica.'}
$appPath=Join-Path $installRoot 'musica-nativa-gio.exe'
$uninstallPath=Join-Path $installRoot 'uninstall-native.ps1'
Assert-NotLink $appPath
Assert-NotLink $uninstallPath
$tmp=Join-Path $installRoot ('.install-'+[Guid]::NewGuid().ToString('N')+'.exe')
try {
    Copy-Item -LiteralPath $source -Destination $tmp
    if ((Get-FileHash -LiteralPath $tmp).Hash -ne (Get-FileHash -LiteralPath $source).Hash) {throw 'Copia incompleta.'}
    if (Test-Path -LiteralPath $appPath) {
        $backup=Join-Path $installRoot ('.previous-install-'+[Guid]::NewGuid().ToString('N')+'.exe')
        [IO.File]::Replace($tmp,$appPath,$backup)
    } else {[IO.File]::Move($tmp,$appPath)}
    Copy-Item -LiteralPath $sourceUninstall -Destination $uninstallPath -Force
    [IO.File]::WriteAllText($marker,$markerText,[Text.Encoding]::ASCII)
} finally {if (Test-Path -LiteralPath $tmp -PathType Leaf){Remove-Item -LiteralPath $tmp -Force}}
if (-not $TestRoot) {
    $menu=Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs\Musica Nativa Gio'
    Assert-NotLink $menu
    New-Item -ItemType Directory -Path $menu -Force | Out-Null
    $shell=New-Object -ComObject WScript.Shell
    $shortcutPath=Join-Path $menu 'Musica Nativa Gio.lnk'
    Assert-NotLink $shortcutPath
    $appShortcut=$shell.CreateShortcut($shortcutPath)
    $appShortcut.TargetPath=$appPath
    $appShortcut.WorkingDirectory=$installRoot
    $appShortcut.IconLocation="$appPath,0"
    $appShortcut.Save()
    $key='HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\MusicaNativaGio'
    New-Item -Path $key -Force | Out-Null
    Set-ItemProperty -LiteralPath $key -Name DisplayName -Value 'Musica Nativa Gio'
    Set-ItemProperty -LiteralPath $key -Name DisplayVersion -Value ((Get-Item -LiteralPath $appPath).VersionInfo.ProductVersion)
    Set-ItemProperty -LiteralPath $key -Name Publisher -Value 'Musica Nativa'
    Set-ItemProperty -LiteralPath $key -Name DisplayIcon -Value $appPath
    Set-ItemProperty -LiteralPath $key -Name UninstallString -Value ('"{0}" -NoProfile -ExecutionPolicy Bypass -File "{1}"' -f (Join-Path $PSHOME 'powershell.exe'),$uninstallPath)
    Set-ItemProperty -LiteralPath $key -Name NoModify -Type DWord -Value 1
    Set-ItemProperty -LiteralPath $key -Name NoRepair -Type DWord -Value 1
    if (-not $NoNotice) {Add-Type -AssemblyName System.Windows.Forms;[Windows.Forms.MessageBox]::Show('Musica Nativa Gio instalada. Tu otra edicion y biblioteca no se han modificado.','Musica Nativa Gio') | Out-Null}
}
Write-Output "Instalacion Gio completa: $appPath"
