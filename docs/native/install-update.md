# Instalación y actualización nativas (Windows x64)

La edición Gio conserva el recurso de Windows (identidad e icono de Música Nativa), pero sus archivos, acceso directo y registro de desinstalación pertenecen únicamente a **Musica Nativa Gio**. La edición Wails y su base de datos no se alteran. No se requiere ni se instala WebView2.

## Compilar y empaquetar, sin publicar

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/build-native.ps1
powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/prepare-native-release.ps1 -Version 1.2.0 -SkipBuild
```

La segunda orden prepara `bin/native-releases/v1.2.0/` con un ejecutable, un instalador IExpress y SHA-256. La versión debe coincidir con internal/core/version.go. El directorio de destino debe estar vacío o no existir; no sobrescribe un paquete terminado. Para producir únicamente el instalador se puede usar `scripts/package-native.ps1 -SkipBuild`. Los recursos del ejecutable salen de build/windows y la compilación nativa. El empaquetado local no publica ni modifica los releases anteriores.

El canal de actualizaciones Gio acepta **exclusivamente** releases oficiales no draft/prerelease con versión semántica creciente y ambos archivos:

- `musica-nativa-gio-windows-amd64.exe`
- `SHA256SUMS-GIO`

El instalador local se denomina `Musica-Nativa-Gio-Setup-v<version>.exe`. El SHA-256 debe contener el nombre exacto del ejecutable nativo. Una release Wails sin estos dos activos no se considera actualizable. No añadirlos a una release histórica sin autorización, validación de paridad y benchmark.

## Actualización voluntaria

Desde 1.2.0 la edición instalada consulta el canal estable en segundo plano una vez después del primer frame saludable y muestra un aviso persistente en la barra lateral si hay una versión compatible. Si falta espacio aparece un indicador junto a Ajustes. No hay temporizador de sondeo, descarga del ejecutable ni instalación automática al iniciar. Ajustes conserva la consulta manual; descargar/aplicar exige confirmar la versión exacta y el reinicio. La edición 1.1.0 requiere realizar la primera consulta manual desde Ajustes → Actualizaciones. Las compilaciones portables no consultan automáticamente ni permiten aplicar actualizaciones. Se validan origen exacto GitHub HTTPS y redirecciones a sus hosts de activos, versión, nombres exactos, tamaño acotado, SHA-256, formato PE Windows amd64 y ruta de la instalación Gio legítima. No se aplica sobre una compilación portable o de desarrollo. El SHA-256 aporta integridad frente a fallos de descarga; **no equivale a una firma Authenticode ni a firma criptográfica independiente del repositorio**.

Un helper espera que el proceso anterior cierre, adquiere el mismo bloqueo exclusivo del perfil Gio, guarda una instantánea consistente de SQLite por VACUUM INTO, conserva el ejecutable anterior y sustituye el candidato. El candidato sólo confirma el arranque al haber recibido AppState y enviado un frame. Si no lo confirma antes de 35 segundos o sale antes, el helper intenta restaurar el ejecutable y reiniciar el anterior. Si otra instancia tiene el perfil, o Windows no permite renombrar el ejecutable, se detiene sin escribir en el perfil ni forzar procesos ajenos. Cada transacción tiene bloqueo de instalación propio. Un cierre inesperado puede dejar un bloqueo residual; en ese caso no se inicia otra instalación hasta revisar manualmente los archivos de recuperación.

El helper **nunca restaura automáticamente la base de datos ni borra datos de la biblioteca**. Conserva el respaldo `library-before-update.db` junto con `previous.exe` en el subdirectorio .native-update-* de la instalación para una recuperación manual si una futura migración de esquema no permite retroceder. Los respaldos se retienen deliberadamente; no deben eliminarse mientras se esté recuperando o actualizando.

## Pruebas y límites

- `go test -tags gio -run TestNativeUpdate -count=1 ./internal/gioapp`: selección de activos propios, rechazo de origen ajeno, checksums, descarga simulada/no sobrescritura, rollback del binario ante fallo de arranque/rename y exclusión del segundo proceso del perfil.
- `go vet -tags gio .`
- `powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/test-native-install.ps1 -Executable (Join-Path (Get-Location) 'bin\\musica-nativa-gio.exe')`: prueba instalación, reinstalación, hash, desinstalación y conservación de un respaldo/perfil sintético en carpeta temporal con espacios y Unicode. No cambia registro ni biblioteca real.
- Preparación IExpress local; los scripts de primera instalación y desinstalación se prueban con prefijo aislado. No se ejecuta el instalador real contra la instalación del usuario.

La prueba anterior del candidato se realizó sin un release Gio posterior. La publicación de 1.1.0 incorpora los activos nativos; la actualización en producción debe verificarse por separado. Las descargas se validan mediante transporte HTTP simulado, y el rollback se verifica con archivos temporales. El helper real fue probado con dos binarios locales y perfil aislado durante el rediseño (sustitución, primer frame saludable, snapshot de 240 pistas e integridad SQLite); aún se requiere verificar el recorrido con dos releases publicadas en Windows limpio. La comprobación de instalación aislada no equivale a la aceptación manual completa en Windows limpio.
