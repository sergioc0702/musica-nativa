# Edición de compatibilidad Wails

La edición Wails utiliza WebView2 y conserva sus activos de compatibilidad en 1.1.0. Esta guía conserva las instrucciones de ese canal; para Gio consulta [la guía principal](../README.md).

## Instalar en Windows

Ejecuta el archivo `Musica-Nativa-Setup-*.exe` de la carpeta `bin`. La instalación es por usuario y no requiere permisos de administrador. Si falta Microsoft Edge WebView2 Runtime, el instalador intentará instalarlo. Luego abre **Música Nativa** desde el menú Inicio y añade las carpetas donde guardas música.

El instalador lo genera el proyecto localmente y no cuenta con firma de editor. Windows puede mostrar una confirmación de seguridad al abrirlo.

La app se abre maximizada y puedes restaurarla y cambiar su tamaño. El tamaño mínimo restaurado es **900 × 560**; la navegación, las cuadrículas y el reproductor se reorganizan según el espacio disponible.

## Actualizaciones dentro de la app

Al abrirse, la app comprueba si hay una versión nueva y, si la hay, marca **Ajustes** con un punto; no descarga nada por su cuenta. En **Ajustes > Actualizaciones**, pulsa **Actualizar**: la app descarga la versión nueva, verifica el SHA-256 publicado junto con el ejecutable, pausa la música y se reinicia ya actualizada. Tu biblioteca y tus preferencias se conservan.

Las versiones se buscan en el repositorio público [`sergioc0702/musica-nativa`](https://github.com/sergioc0702/musica-nativa): el botón solo encuentra las versiones publicadas allí como release.

### Publicar una versión

GitHub Actions compila, prueba y publica cada versión (`.github/workflows/release.yml`):

1. Cambia la versión con `.\scripts\set-version.ps1 -Version x.y.z`; actualiza `internal/core/version.go`, `build/config.yml` y `scripts/install.ps1`. Las propiedades del `.exe` en Windows toman la versión de `internal/core/version.go`.
2. Opcional: escribe las notas del release en `docs/releases/vX.Y.Z.md`. Sin ese archivo, GitHub genera la lista de cambios.
3. Haz commit, crea la etiqueta y súbelas:

   ```powershell
   git commit -am "Versión x.y.z"
   git tag vX.Y.Z
   git push origin master vX.Y.Z
   ```

Al recibir la etiqueta, o un commit explícito de master con el mensaje exacto `Release vX.Y.Z`, el flujo compila y verifica ambas ediciones antes de publicar el release `vX.Y.Z` con `musica-nativa-windows-amd64.exe` (lo que descarga el actualizador), `Musica-Nativa-Setup-vX.Y.Z.exe` (para instalaciones nuevas) y `SHA256SUMS`. Asimismo incluye los tres activos Gio con sus nombres propios. Los pushes ordinarios a `master` compilan y prueban ambas ediciones y guardan los paquetes 14 días como artefactos, sin crear release.

Para generar los mismos archivos en tu equipo sin publicar nada, ejecuta `.\scripts\prepare-release.ps1 -Version x.y.z`; quedan en `bin/releases/vX.Y.Z`.

## Desarrollo

Requisitos: Windows 10/11 de 64 bits, Go, Node.js/npm, GCC compatible con MinGW-w64 para CGO, Wails 3 CLI y Microsoft Edge WebView2 Runtime.

Desde la raíz del proyecto:

```powershell
npm --prefix frontend ci
wails3 task dev
```

Compilar y crear el instalador:

```powershell
wails3 task build
wails3 task package
```

El ejecutable de desarrollo queda en `bin/musica-nativa.exe`. El instalador queda en `bin/Musica-Nativa-Setup-*.exe`.

La librería de audio `malgo` se usa desde `third_party/malgo`, una copia con un parche que evita que la app se bloquee cuando el dispositivo de audio está ocupado; [`third_party/malgo/MUSICA-NATIVA.md`](../third_party/malgo/MUSICA-NATIVA.md) explica el cambio y cómo actualizarla.

## Datos locales

La base de datos, las preferencias, los temas y los metadatos de la biblioteca se guardan en `%APPDATA%\MusicaNativa\library.db`. Al desinstalar se conserva esta carpeta para no borrar playlists ni preferencias.

## Tecnologías

Go y Wails 3; React, TypeScript, Motion y CSS propio; malgo/miniaudio para salida WASAPI; SQLite para la biblioteca y las playlists.

### Prueba de integración multimedia en Windows

En Frame-Rust, elige **Música → Reproductor → Cualquier aplicación** y reproduce una canción en Música Nativa. La información procede de Windows, sin activar una API web ni cambiar el motor WASAPI.
Para verificar la integración real en una sesión interactiva de Windows, con salida de audio compartida:

```powershell
$env:MUSICA_NATIVA_SMTC_TEST = '1'
go test -run '^TestWindowsMediaSessionEndToEnd$' -v ./internal/core
Remove-Item Env:MUSICA_NATIVA_SMTC_TEST
```

La prueba usa una biblioteca temporal y archivos WAV silenciosos. Las pruebas habituales no necesitan una sesión multimedia interactiva. La integración usa [smtc-suite-go](https://github.com/xiaowumin-mark/smtc-suite-go/tree/d4b614a094ec3955247987747faea1aeae083318) (MIT), fijada en go.mod. Si Windows no permite publicar la sesión, Música Nativa continúa reproduciendo audio normalmente.
