# Contrato entre el frontend y el backend

[service.go](service.go) define lo que la interfaz puede pedir. [snapshots.go](snapshots.go) agrupa los resultados que necesita una vista. El audio, la base de datos y la ventana se construyen fuera de este paquete.

| Interfaz | Responsabilidad | Implementación |
| --- | --- | --- |
| `OpenSession` y `Session` | Abrir, iniciar y cerrar el perfil | [Perfil](../backend/profile.go) y [servicio](../backend/service.go) |
| `Catalog` | Consultar la biblioteca, abrir carátulas y modificar listas o carpetas | [Catálogo](../backend/catalog/library.go), [escaneo](../backend/catalog/scan.go) y [carátulas](../backend/catalog/artwork.go) |
| `Player` | Reproducir y ajustar el sonido | [Reproducción](../backend/playback/transport.go) y [audio](../backend/playback/settings.go) |
| `Queue` | Reproducir una lista o mezcla y editar la cola | [Selección](../backend/playback/selection.go) y [cola](../backend/playback/queue.go) |
| `LyricEditor` | Consultar y guardar letras, exportar LRC y procesar lotes | [Letras](../backend/lyrics/editor.go) y [lotes](../backend/lyrics/batch.go) |
| `Appearance` | Aplicar temas y validar fondos | [Temas](../backend/appearance/themes.go) y [fondos](../backend/appearance/background.go) |
| `Events` | Avisar a la ventana de cambios en el motor | [Puente del frontend](../frontend/session/bridge.go) |
| [Updates](updates.go) | Consultar versiones y preparar una actualización confirmada | [Cliente](../backend/updater/client_windows.go) |

## Cómo se añade una operación

1. Declara la operación en la interfaz más específica y utiliza tipos de [domain](../domain/README.md) cuando ya existan.
2. Implementa la operación en el backend y comprueba sus efectos con una prueba local.
3. En el frontend, envía las operaciones que requieren trabajo de fondo mediante [State.Send](../frontend/ui/commands.go). Si devuelve `false`, conserva la vista actual. Si acepta la orden, aplica el resultado al estado visual durante el procesamiento de eventos.
4. Ejecuta `go test ./internal/architecture ./internal/backend/... ./internal/frontend/...`.

`Session` incluye `Start` y `Close`. Los manejadores reciben solo `Service`, así que un botón no tiene acceso al cierre ni al almacén. El compilador comprueba la compatibilidad de ambas implementaciones. [Las pruebas del puente](../frontend/session/bridge_test.go) muestran cómo simular una sesión.

[version.go](version.go) mantiene la versión que usan el ejecutable, los recursos de Windows y el actualizador.
