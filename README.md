# Música Nativa

Reproductor de música local para Windows 10/11 x64, escrito en Go. La interfaz nativa Gio permite escuchar y organizar tu biblioteca sin un navegador integrado ni conexión obligatoria.

> **Estado:** la versión 1.2.0 incorpora el rediseño Aurora y las optimizaciones de Gio y mantiene los activos Wails de compatibilidad. Son ediciones separadas y no comparten una base de datos activa. Consulta las releases para comprobar los paquetes publicados.

## Funciones

- Biblioteca MP3, WAV y FLAC organizada por canciones, álbumes, artistas y carpetas; imágenes y metadatos locales.
- Búsqueda, favoritos, playlists, cola editable, repetición, reproducción aleatoria, historial y mezcla del día.
- Salida WASAPI compartida y modo exclusivo opcional, selección de dispositivo, ecualizador de diez bandas con preajustes y controles multimedia SMTC (compatible con Frame-Rust).
- Temas personalizados, colores, imagen de fondo, navegación por teclado y diagnóstico.
- Letras locales y sincronizadas, editor por línea y palabra, exportación LRC sin sobrescribir, búsqueda explícita y por lotes cancelable mediante [LRCLIB](https://lrclib.net).
- Instalación por usuario y aviso automático de versiones al iniciar la edición instalada y actualización nativa voluntaria con verificación SHA-256 y recuperación del ejecutable anterior si no inicia.

## Descargar e instalar

Descarga la edición Gio desde las [releases públicas](https://github.com/sergioc0702/musica-nativa/releases) cuando sus activos estén disponibles. El instalador se distingue por el nombre Gio; los activos sin Gio corresponden al canal Wails. Los instaladores no tienen firma Authenticode.

Instala Gio mediante `Musica-Nativa-Gio-Setup-v<version>.exe` y abre **Música Nativa Gio** desde Inicio. No requiere WebView2. Añade las carpetas donde guardas tus canciones; el reproductor no las copia ni modifica. La edición nativa conserva su biblioteca al desinstalarse.

## Desarrollo y pruebas (Gio)

Requisitos: Windows x64, Go (versión indicada en `go.mod`), GCC compatible con MinGW-w64/CGO y PowerShell. No es necesario instalar Node.js ni Wails CLI para compilar Gio.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/build-native.ps1
.\bin\musica-nativa-gio.exe
```

El script ejecuta las pruebas y go vet, genera los recursos Windows y compila el ejecutable nativo. Para preparar un paquete local sin publicarlo:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/prepare-native-release.ps1 -Version 1.2.0 -SkipBuild
```

Cambia el número de versión solo cuando coincida con `internal/core/version.go`. Los archivos quedan en `bin/native-releases/v<version>/`. Para revisar únicamente las pruebas:

```powershell
go test -tags gio ./...
go vet -tags gio ./...
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/test-native-install.ps1 -Executable bin/musica-nativa-gio.exe
```

Este último ensayo usa una instalación aislada, no tus datos personales.

## Datos locales e importación

Gio usa `%APPDATA%\MusicaNativaGio\library.db`. Wails usa `%APPDATA%\MusicaNativa\library.db`.

Antes de abrir Gio por primera vez puedes importar voluntariamente una instantánea del perfil de Wails:

```powershell
.\bin\musica-nativa-gio.exe --import-stable
```

La importación no sustituye un perfil Gio existente ni modifica la base original. No borres la base de datos si ya usabas Gio; conserva un respaldo de ambos perfiles.

## Documentación

- [Arquitectura y organización del código](docs/architecture.md)
- [Letras y editor de sincronización](docs/native/lyrics.md)
- [Instalación, actualizaciones, recuperación y publicación de Gio](docs/native/install-update.md)
- [Resultados del candidato integrado y límites de la verificación](docs/performance/gio-candidato-integrado.md)
- [Edición de compatibilidad Wails y publicación](docs/legacy-wails.md)
- [Índice de documentación, notas de versión y licencias](docs/README.md)

La biblioteca de audio usa una copia de malgo con un [parche documentado](third_party/malgo/MUSICA-NATIVA.md). No se cambió el motor al migrar la interfaz.
