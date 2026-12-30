# Backend de Música Nativa

[profile.go](profile.go) abre el perfil de Windows. [service.go](service.go) conecta el catálogo, el reproductor, las letras y la apariencia en una sesión que cumple [contract.Session](../contract/service.go). La sesión inicia los servicios, obtiene el estado completo de la aplicación y libera los recursos al cerrar.

## Dónde trabajar

| Carpeta | Responsabilidad |
| --- | --- |
| [catalog](catalog/) | Carpetas, listas, carátulas y [coordinación del escaneo](catalog/controller.go). |
| [scanner](scanner/) | Recorrido del disco y lectura de metadatos. |
| [audiofile](audiofile/) | Detección de formatos y apertura de MP3, WAV y FLAC para el escáner y el reproductor. |
| [playback](playback/) | [Selección](playback/selection.go), controles, sincronización de la cola, historial, preferencias y controles multimedia de Windows. |
| [audio](audio/) | Decodificación, búfer PCM, ecualización y salida WASAPI. |
| [queue](queue/) | Orden de pistas, cursor, repeticiones y modo aleatorio. |
| [lyrics](lyrics/) | Edición, consultas a LRCLIB y procesamiento por lotes. |
| [lyricsfile](lyricsfile/) | Lectura y exportación de archivos de letras. Las reglas de LRC están en el [dominio](../domain/lyrics/). |
| [appearance](appearance/) y [themeimage](themeimage/) | Guardado y aplicación de temas, validación y lectura de fondos. |
| [storage](storage/) | SQLite, esquema, migraciones, copias del perfil y consultas por tipo de dato. |
| [updater](updater/) | Comprobación y aplicación de actualizaciones de Windows. |
| [internal/testkit](internal/testkit/) | Archivos temporales y perfiles de prueba compartidos por los paquetes del backend. |

## Cómo colaboran los servicios

Al quitar una carpeta, [catalog](catalog/library.go) pide a [storage](storage/) que determine las pistas disponibles. La sesión le entrega al catálogo la función `Player.Retain` al crearlo. Al llamarla, el reproductor ajusta la cola bajo su propio bloqueo, sin que el catálogo tenga acceso al dispositivo de audio.

Los servicios envían notificaciones a través de [contract.Events](../contract/service.go). El [puente de la ventana](../frontend/session/bridge.go) decide cuándo actualizar la interfaz. Al cerrar, la sesión detiene los trabajos de letras, la escucha de eventos y el escaneo antes de liberar el dispositivo y la base de datos.

## Pruebas

Desde la raíz, ejecuta `go test ./internal/backend/...` para todos los servicios o `go test ./internal/backend/catalog ./internal/backend/playback` para el recorrido de biblioteca y cola. Las pruebas de ciclo de vida viven en [service_test.go](service_test.go).
