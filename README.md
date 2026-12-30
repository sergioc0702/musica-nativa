# Música Nativa

Reproductor de música local para Windows 10 y 11 de 64 bits. Música Nativa Gio utiliza una interfaz gráfica nativa en Go, sin WebView2, y está diseñado para organizar y escuchar tu colección con una experiencia ligera, personalizable y sin conexión obligatoria.

**Versión estable: [1.3.0](https://github.com/sergioc0702/musica-nativa/releases/tag/v1.3.0)** · [Descargar instalador Gio](https://github.com/sergioc0702/musica-nativa/releases/download/v1.3.0/Musica-Nativa-Gio-Setup-v1.3.0.exe) · [Notas de la versión](docs/releases/v1.3.0.md)

## Qué puedes hacer

| Área | Funciones |
| --- | --- |
| Biblioteca | MP3, WAV y FLAC; canciones, álbumes, artistas, carpetas, búsqueda, favoritos, playlists, historial, mezcla diaria y recomendaciones locales. |
| Reproducción | WASAPI compartido o exclusivo, selección de dispositivo, volumen, aleatorio, repetición, cola editable y ecualizador de diez bandas con preajustes. |
| Interfaz | Tema Aurora escritorio, navegación plegable, diseño responsivo, controles inferiores y paneles flotantes de letras, cola y ecualizador. |
| Personalización | Cinco familias visuales y 28 paletas incluidas, editor de colores, duplicación de temas, imágenes de fondo locales y marco de ventana coordinado con el tema cuando Windows lo admite. |
| Letras | Lectura local y sincronizada, edición y marcado por línea o palabra, exportación LRC y búsqueda voluntaria en LRCLIB por pista o por lotes. |
| Integración | Controles multimedia de Windows mediante SMTC, compatibles con aplicaciones como Frame-Rust que consulten las sesiones del sistema. |
| Mantenimiento | Diagnóstico, consulta de nuevas versiones al iniciar la edición instalada, instalación voluntaria y recuperación del ejecutable anterior si falla el arranque. |

## Instalar o actualizar

1. Descarga `Musica-Nativa-Gio-Setup-v1.3.0.exe` desde la [release oficial](https://github.com/sergioc0702/musica-nativa/releases/tag/v1.3.0).
2. Ejecuta el instalador por usuario y abre **Música Nativa Gio** desde Inicio.
3. Pulsa **Añadir música** y selecciona las carpetas donde tienes tus canciones.

Gio no requiere Microsoft Edge WebView2. El instalador no trae música ni modifica tus archivos de audio. Los ejecutables no tienen firma Authenticode; comprueba el origen y el [SHA-256](docs/native/install-update.md) antes de ejecutarlos.

Si ya tienes una versión anterior de Gio con actualizador, puedes usar **Ajustes** y la opción de búsqueda de nuevas versiones. Desde 1.2.0 se consulta el canal estable al iniciar la instalación oficial y se muestra un aviso si hay una nueva versión. La descarga y el reinicio requieren una decisión del usuario.

[Guía de instalación y actualización](docs/native/install-update.md) · [Manual de uso](docs/native/usage.md)

## Rendimiento

La interfaz no necesita un navegador integrado. La suspensión del dispositivo WASAPI en reposo, la carga selectiva de fuentes, la reutilización de instantáneas y la decodificación agrupada de carátulas reducen trabajo evitable sin rebajar las resoluciones de las portadas. Las pruebas comparativas se realizan con bibliotecas sintéticas y el mismo equipo.

- Hasta **31,5 % menos memoria privada comprometida** al retornar a Inicio después de recorrer una biblioteca sintética con carátulas de 3000 × 3000 (314,9 a 215,7 MiB), respecto al candidato inmediatamente anterior a esa optimización.
- En la prueba de energía anterior, CPU en pausa de 0,217 % a 0,042 % de la capacidad total del equipo.
- No son cifras universales ni mediciones directas de batería; consulta la metodología y las limitaciones en el [informe de rendimiento](docs/performance/README.md).

## Datos y privacidad

Tu biblioteca, temas, favoritos, letras y ajustes se almacenan en `%APPDATA%\MusicaNativaGio\library.db`. La aplicación reproduce los archivos desde su ubicación original. Quitar una carpeta del catálogo no elimina los archivos del disco; desinstalar Gio conserva el perfil.

Las búsquedas de letras por Internet son voluntarias y consultan LRCLIB con metadatos musicales. La comprobación de actualizaciones consulta el repositorio oficial de GitHub. No necesitas una cuenta de streaming.

Si vienes de una edición anterior a Gio, tienes un perfil separado en `%APPDATA%\MusicaNativa\library.db`. La importación inicial de una instantánea se realiza explícitamente y nunca sobrescribe una biblioteca Gio existente.

## Familias visuales en 1.3.0

La versión 1.3.0 incluye las familias Estándar, Brutalista, Terminal, Mixtape y Vaporwave, con paletas independientes y movimiento nativo acotado. La arquitectura separa geometría, identidad visual, composición de UI y motor. Consulta el [mapa de arquitectura](docs/architecture.md).

## Desarrollar

La aplicación se inicia en [main.go](main.go). El [frontend](internal/frontend/README.md) dibuja la ventana y el [backend](internal/backend/README.md) administra el catálogo y la reproducción. Ambas partes usan el [contrato de la aplicación](internal/contract/README.md). Las reglas compartidas se encuentran en [domain](internal/domain/README.md).

Empieza por [Cómo leer el código](docs/leer-el-codigo.md) para seguir el recorrido de una canción, desde un clic hasta la salida de audio.

Requiere Windows x64, la versión de Go especificada en [go.mod](go.mod) (1.26), GCC MinGW-w64/CGO y PowerShell. No requiere Node.js, un frontend web ni WebView2.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/build-native.ps1
.\bin\musica-nativa-gio.exe
```

El script compila y comprueba las pruebas y el grafo de dependencias nativo. Consulta la [guía de desarrollo y publicación](docs/development.md) para pruebas, compilación, recursos, perfiles aislados, empaquetado y release.

## Documentación

| Guía | Contenido |
| --- | --- |
| [Manual de uso](docs/native/usage.md) | Biblioteca, reproducción, temas, paneles, atajos y solución de problemas. |
| [Instalación y actualizaciones](docs/native/install-update.md) | Instalación, migración, verificación, respaldo y recuperación. |
| [Letras y sincronización](docs/native/lyrics.md) | Editor de letras, LRC y búsquedas. |
| [Diseño e identidad](docs/native/design/README.md) | Interfaz Aurora, principios visuales y recursos. |
| [Cómo leer el código](docs/leer-el-codigo.md) | Sigue una canción desde el clic hasta los altavoces y localiza dónde hacer cambios. |
| [Arquitectura](docs/architecture.md) | Capas, responsabilidades, datos, eventos y rendimiento. |
| [Desarrollo y releases](docs/development.md) | Entorno, pruebas, CI y publicación controlada. |
| [Rendimiento](docs/performance/README.md) | Resultados, metodología y límites. |
| [Verificación 1.2.0](docs/releases/verification-1.2.0.md) | Release oficial, sumas SHA-256 y actualización real. |
| [Índice completo](docs/README.md) | Compatibilidad, versiones anteriores y licencias de terceros. |

El código de desarrollo posterior a 1.3.0 contiene únicamente Gio; la 1.3.0 es la última release histórica que incluía la edición web de compatibilidad. No se modifican sus archivos publicados ni los perfiles anteriores. La biblioteca de audio usa una copia de [malgo con un parche documentado](third_party/malgo/MUSICA-NATIVA.md).
