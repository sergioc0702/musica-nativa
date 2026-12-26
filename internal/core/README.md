# Servicio de dominio

libraryservice.go, service_*.go, queue*.go, history.go, lyrics*.go,
lrclib.go y media_session*.go coordinan operaciones, eventos y estado del
servicio. host_gio.go y host_wails.go exponen el contrato de cada edición.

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
