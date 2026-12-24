param([Parameter(Mandatory=$true)][string]$Executable)
$ErrorActionPreference='Stop'
$test=Join-Path $env:TEMP ('MusicaNativaGio-Test-'+[Guid]::NewGuid().ToString('N')+' espacio '+[char]241)
$payload=Join-Path $test 'package'
New-Item -ItemType Directory -Path $payload -Force | Out-Null
Copy-Item -LiteralPath $Executable -Destination (Join-Path $payload 'musica-nativa-gio.exe')
Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'install-native.ps1') -Destination $payload
Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'uninstall-native.ps1') -Destination $payload
# Sintético, no biblioteca real ni registro de Windows.
$profile=Join-Path $test 'profile-sentinel.db'
[IO.File]::WriteAllText($profile,'synthetic')
$hashBefore=(Get-FileHash -LiteralPath $profile).Hash
& (Join-Path $payload 'install-native.ps1') -TestRoot $test -NoNotice
$root=Join-Path $test 'install'
$installed=Join-Path $root 'musica-nativa-gio.exe'
if ((Get-FileHash -LiteralPath $installed).Hash -ne (Get-FileHash -LiteralPath $Executable).Hash){throw 'Hash instalacion no coincide'}
if ([IO.File]::ReadAllText((Join-Path $root 'native-install.marker')) -cne ('MusicaNativaGio-v1'+[char]10)){throw 'Marcador invalido'}
# Reinstalacion atómica, copia previa retenida.
& (Join-Path $payload 'install-native.ps1') -TestRoot $test -NoNotice
$backups=@(Get-ChildItem -LiteralPath $root -Filter '.previous-install-*.exe')
if($backups.Count -ne 1 -or (Get-FileHash -LiteralPath $backups[0].FullName).Hash -ne (Get-FileHash -LiteralPath $Executable).Hash){throw 'No se conservo respaldo'}
& (Join-Path $root 'uninstall-native.ps1') -TestRoot $test -NoNotice
if (Test-Path -LiteralPath $installed){throw 'No se desinstalo'}
if (-not (Test-Path -LiteralPath $backups[0].FullName)){throw 'El respaldo fue eliminado'}
if ((Get-FileHash -LiteralPath $profile).Hash -ne $hashBefore){throw 'El perfil sintetico cambio'}
# Reinstalar en la carpeta que conserva un respaldo.
& (Join-Path $payload 'install-native.ps1') -TestRoot $test -NoNotice
if (-not (Test-Path -LiteralPath $installed)){throw 'No se pudo reinstalar'}
& (Join-Path $root 'uninstall-native.ps1') -TestRoot $test -NoNotice
Write-Output "PASS instalacion, reinstalacion, desinstalacion y conservacion aisladas. Prueba: $test"
# Limpieza de archivos creados exclusivamente en esta prueba; sin borrado recursivo.
foreach($name in @('musica-nativa-gio.exe','install-native.ps1','uninstall-native.ps1')){Remove-Item -LiteralPath (Join-Path $payload $name) -Force}
Remove-Item -LiteralPath $payload
Remove-Item -LiteralPath $profile -Force
foreach($backup in $backups){Remove-Item -LiteralPath $backup.FullName -Force}
Remove-Item -LiteralPath (Join-Path $root 'native-install.marker') -Force
Remove-Item -LiteralPath $root
Remove-Item -LiteralPath $test
