# Servicio de dominio

Las dos interfaces envían sus órdenes a [LibraryService](libraryservice.go).
Para seguir una orden, elige el archivo según lo que quieras hacer.

| Acción | Archivo |
| --- | --- |
| Leer o editar el catálogo | [service_catalog.go](service_catalog.go) |
| Buscar canciones en las carpetas | [service_scan.go](service_scan.go) |
| Cancelar y reiniciar una búsqueda de archivos | [scan_controller.go](scan_controller.go) |
| Elegir la pista que se va a reproducir | [service_playback.go](service_playback.go) y [queue.go](queue.go) |
| Cambiar el dispositivo o el ecualizador | [service_audio_settings.go](service_audio_settings.go) |
| Comunicar cambios a la ventana | [service_events.go](service_events.go) |
| Seleccionar un tema | [service_themes.go](service_themes.go) |

Los archivos [host_gio.go](host_gio.go) y [host_wails.go](host_wails.go)
adaptan el servicio a cada interfaz.

- [audio/](audio/): PCM, WASAPI, decodificación, DSP, pruebas y fixtures.
- [storage/](storage/): SQLite, migraciones, catálogo, listas, temas, letras,
  historial, preferencias y snapshots consistentes.
- [artwork/](artwork/): validación de imágenes y URL de carátulas.
- [../library/](../library/): clasificación y escaneo de archivos.
- [../themes/](../themes/): catálogo de paletas, independiente de la UI.

Los puentes audio_bridge.go y storage_bridge.go conservan nombres y reglas
de los contratos de servicio; los paquetes internos no acceden al estado
mutable de LibraryService. No debe haber SQL fuera de storage ni acceso
de la interfaz a campos internos de audio.
