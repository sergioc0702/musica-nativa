# Arquitectura de Música Nativa

El proyecto contiene dos interfaces construidas sobre un mismo motor en Go. Gio es la nueva interfaz; Wails permanece como canal de compatibilidad con la edición Wails hasta que se autorice y verifique su retirada.

## Mapa del repositorio

| Ruta | Responsabilidad |
| --- | --- |
| `native_*.go` | Interfaz Gio: ciclo de eventos, navegación, listas, controles, letras, temas, perfil y actualización. |
| `main.go`, `host_wails.go`, `frontend/` | Entrada Wails, diálogo de sistema anfitrión e interfaz web de compatibilidad; generación de bindings y pruebas de frontend. |
| `audio.go`, `equalizer.go`, `queue.go`, `media_session*.go` | Reproducción, ecualizador, cola y controles multimedia de Windows. |
| `libraryservice.go`, `store.go`, `history.go`, `artwork.go`, `internal/library/` | Servicio de biblioteca, SQLite, historial y metadatos/carátulas. |
| `lyrics*.go`, `lrclib.go` | Lectura, búsqueda explícita, sincronización/guardado y exportación de letras. |
| `updates.go`, `native_update_*.go` | Canales de actualización independientes para Wails y Gio. |
| `scripts/`, `build/`, `cmd/` | Compilación, recursos Windows, empaquetado, instalación y verificación. |
| `*_test.go`, `frontend/src/**/*.test.ts`, `audio-testdata/` | Pruebas y recursos de prueba con sus avisos de licencia. |
| `third_party/malgo/` | Dependencia local parcheada; conservar fuentes, licencia y pruebas. |
| `.github/workflows/` | Automatización de compilación de ambas ediciones, publicación explícita y candidato Gio sin publicación. |
| `docs/` | Guías actuales, auditorías, historial de versiones y licencias. |

## Flujo de datos

La interfaz Gio envía comandos a una cola del servicio compartido; los trabajos de audio, SQLite y carga de imágenes no se realizan en el hilo de dibujado. El estado devuelto alimenta las vistas nativas. El frontend Wails conserva su transporte de eventos y bindings. Ambas interfaces usan el servicio de biblioteca, la salida WASAPI, SQLite y SMTC.

La compilación con `-tags gio` selecciona la entrada nativa, y la compilación sin esa etiqueta conserva Wails. Las bases de datos no deben compartirse entre procesos. La importación es explícita y no sobrescribe.

El modo de diagnóstico `MN_GIO_PROBE=1` permite controlar una instancia de prueba por stdin y obtener respuestas estructuradas; `MN_GIO_BENCH_ISOLATE_INPUT=1` solo se aplica bajo ese modo. No debe activarse para usos normales.

## Verificación y distribución

- Ejecutar las pruebas de Go y vet con y sin etiqueta Gio (sin ella, construir previamente el frontend).
- Mantener pruebas unitarias, recursos de prueba con avisos de licencia y comprobaciones aisladas de instalación/desinstalación.
- El candidato integrado fue probado en laboratorio Windows y comparado en tres pares; consultar el [dictamen](performance/gio-candidato-integrado.md). La aceptación manual completa, la instalación limpia y una actualización real entre versiones nativas publicadas siguen siendo pruebas distintas.
- No confundir el canal de prueba Gio con una release pública. La publicación debe revisarse y utilizar una versión superior a la ya instalada.

Las etapas de prototipo y migración intermedia están conservadas en el historial Git; este documento reemplaza esas guías obsoletas. El dictamen integrado conserva las mediciones originales. Consultar también la [guía del instalador y actualizador](native/install-update.md).
