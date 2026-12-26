# Edición de compatibilidad Wails

La edición principal de Música Nativa desde 1.1.0 es Gio. La [versión 1.3.0](https://github.com/sergioc0702/musica-nativa/releases/tag/v1.3.0) sigue publicando la edición Wails separada para quienes necesitan su interfaz de compatibilidad; usa WebView2 y no contiene todas las mejoras visuales específicas de Gio. Si quieres la interfaz Aurora nativa, consulta el [manual Gio](native/usage.md).

## Instalación

Descarga `Musica-Nativa-Setup-v1.3.0.exe` (sin «Gio») del release oficial. La instalación es por usuario y no requiere permisos de administrador. Si falta Microsoft Edge WebView2 Runtime, el instalador intenta instalarlo. Abre **Música Nativa** desde Inicio.

El ejecutable de actualización Wails es `musica-nativa-windows-amd64.exe` y su manifiesto es `SHA256SUMS`. No intercambies activos nativos y Wails. Los ejecutables no tienen firma Authenticode; verifica el origen y los SHA-256.

## Actualizaciones y datos

Al abrirse, Wails comprueba si hay una versión nueva y, si la hay, marca Ajustes. En **Ajustes → Actualizaciones**, decide actualizar para que la app descargue el ejecutable, verifique su SHA-256 y reinicie. El canal obtiene versiones de las releases oficiales de GitHub. Su procedimiento de actualización no es el helper nativo de Gio.

El catálogo, las preferencias, temas, metadatos, listas y letras se guardan en `%APPDATA%\MusicaNativa\library.db`. Desinstalar Wails conserva este perfil. Gio utiliza `%APPDATA%\MusicaNativaGio\library.db`. La importación inicial de una instantánea de Wails a Gio es voluntaria, está explicada en la [guía de instalación](native/install-update.md) y nunca sobrescribe un perfil Gio existente.

## Desarrollo y publicación

La interfaz utiliza React, TypeScript, Motion, CSS, Wails 3 y WebView2. El motor Go, malgo/miniaudio, WASAPI, SQLite y los modelos de biblioteca se comparten con Gio.

```powershell
# Windows x64, Go, Node.js/npm, GCC MinGW-w64, Wails 3 CLI, WebView2
npm --prefix frontend ci
wails3 task legacy:dev
wails3 task legacy:build
wails3 task legacy:package
```

El ejecutable queda en `bin/musica-nativa.exe`, y el instalador en `bin/Musica-Nativa-Setup-*.exe`. Para preparar los activos locales de publicación utiliza `scripts/prepare-release.ps1 -Version 1.2.0`. Los detalles de la publicación de ambos canales, sus pruebas y el versionado sincronizado están en la [guía de desarrollo](development.md).

La dependencia local de audio se mantiene en `third_party/malgo`; su [parche y procedimiento](../third_party/malgo/MUSICA-NATIVA.md) documentan la resolución de bloqueos en la enumeración del dispositivo.

## Integración multimedia

Ambas ediciones publican metadatos y controles a Windows mediante SMTC. Para comprobar Frame-Rust, elige **Música → Reproductor → Cualquier aplicación** y reproduce una pista; Frame-Rust consume la información de Windows, no una API web del reproductor. La prueba de integración se ejecuta con WAV silenciosos y perfil temporal:

```powershell
$env:MUSICA_NATIVA_SMTC_TEST = '1'
go test -tags wails -run '^TestWindowsMediaSessionEndToEnd$' -v ./internal/core
Remove-Item Env:MUSICA_NATIVA_SMTC_TEST
```

La versión 1.3.0 aprobó la compilación de Wails y sus 59 pruebas frontend, junto con las pruebas Go. La actualización real de esta entrega se verificó en **Gio**, no mediante el instalador Wails. Consulta [el registro de verificación](releases/verification-1.2.0.md).
