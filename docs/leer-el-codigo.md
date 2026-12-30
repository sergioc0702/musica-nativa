# Cómo leer Música Nativa

Abre [main.go](../main.go). Ahí se conectan [backend.OpenProfile](../internal/backend/profile.go), el [cliente de actualizaciones](../internal/backend/updater/client_windows.go) y [frontend.Run](../internal/frontend/app.go). La ventana conoce las operaciones declaradas en [contract/service.go](../internal/contract/service.go). El backend decide cómo ejecutarlas.

Para entender el estado de la ventana, sigue estos tres archivos. [ui/setup.go](../internal/frontend/ui/setup.go) prepara los controles, [ui/state.go](../internal/frontend/ui/state.go) agrupa lo que recuerda cada sección y [window/events.go](../internal/frontend/window/events.go) actualiza esos datos cuando llegan resultados del motor.

En Go, los archivos de una carpeta que declaran el mismo `package` trabajan juntos. Por eso puedes encontrar la estructura `AudioPlayer` en un archivo y sus funciones en otros. En `func (p *AudioPlayer) Play(...)`, la letra `p` representa al reproductor sobre el que se ejecuta la acción.

## Sigue una canción desde la biblioteca

1. **Seleccionas una fila.** En [commands/player.go](../internal/frontend/commands/player.go), `commands.Play(u, i)` envía la lista visible y la posición seleccionada a `PlaySelection`. Si estás viendo la cola, [commands/queue.go](../internal/frontend/commands/queue.go) identifica la fila para no confundir canciones repetidas.
2. **La orden llega al núcleo.** [State.Send](../internal/frontend/ui/commands.go) intenta poner la orden en la cola del [puente](../internal/frontend/session/bridge.go). Si hay espacio, `serve` ejecuta la orden en segundo plano. Así la ventana puede seguir respondiendo mientras se procesa la orden.
3. **El backend prepara la reproducción.** En [playback/selection.go](../internal/backend/playback/selection.go), `playableIDs` descarta los archivos no disponibles y calcula la posición correcta. `startSelection` valida la pista, abre el archivo en el reproductor y actualiza la cola si el inicio tuvo éxito.
4. **El motor lee el archivo.** En [audio.go](../internal/backend/audio/audio.go), `Play` llama a `playAt`. [audiofile.Open](../internal/backend/audiofile/open.go) selecciona el lector de MP3, WAV o FLAC que también utiliza el escáner. Después, [decode](../internal/backend/audio/decoder.go) prepara el sonido.
5. **Windows pide sonido en bloques.** [pcm_ring.go](../internal/backend/audio/pcm_ring.go) guarda temporalmente las muestras. [render.go](../internal/backend/audio/render.go) las extrae, aplica el ecualizador y el volumen y entrega el bloque al dispositivo configurado en [output.go](../internal/backend/audio/output.go).

El evento `PlaybackChanged` avisa a la ventana de que puede actualizarse. En [window/frame.go](../internal/frontend/window/frame.go), `nativePlaybackSnapshot` lee el estado actual y reconstruye la cola solo cuando hace falta.

Para comprobar el último paso sin emitir sonido, abre [render_test.go](../internal/backend/audio/render_test.go). La prueba simula que queda un solo cuadro de sonido y Windows pide dos. El segundo debe quedar en silencio.

```powershell
go test ./internal/backend/audio -run TestRenderLastFrameThenSilence -v
```

## Dónde cambiar cada cosa

| Quiero cambiar… | Empieza aquí |
| --- | --- |
| Los botones del reproductor | [Vista](../internal/frontend/player/bar.go) y [acciones](../internal/frontend/commands/player.go) |
| Los álbumes, artistas y búsqueda | [Agrupación](../internal/domain/collection/groups.go) y [filtrado](../internal/domain/collection/rows.go) |
| Qué aparece en Inicio | [Selección de contenido](../internal/domain/collection/overview.go) y [vista](../internal/frontend/library/home.go) |
| Las letras y los tiempos | [Lectura](../internal/domain/lyrics/parse.go), [edición](../internal/domain/lyrics/timing.go) y [exportación](../internal/backend/lyricsfile/files.go) |
| El orden de reproducción | [Reglas de la cola](../internal/backend/queue/) y [órdenes](../internal/backend/playback/queue.go) |
| La detección de canciones | [Escaneo](../internal/backend/catalog/scan.go) y [lectura de archivos](../internal/backend/scanner/scan.go) |
| Qué pasa al cambiar las carpetas mientras se buscan canciones | [Controlador de escaneo](../internal/backend/catalog/controller.go) |
| Los datos que se guardan al cerrar | [Almacenamiento SQLite](../internal/backend/storage/) |
| Los colores de una familia visual | [Familias de temas](../internal/domain/themes/) y [catálogo](../internal/domain/themes/catalog/) |
| El espacio entre elementos | [Geometría de las pantallas](../internal/frontend/geometry/) |
| Las bandas del ecualizador | [Procesamiento del sonido](../internal/backend/audio/equalizer.go) |

## Comprobar un cambio

Para trabajar en una sola función puedes ejecutar sus pruebas desde la raíz.

```powershell
go test ./internal/domain/collection
go test ./internal/domain/lyrics
go test ./internal/backend/queue
go test ./internal/backend ./internal/backend/catalog ./internal/backend/playback -run 'TestRemoving|TestRescan|TestShutdown|TestPlaySelection'
go test ./internal/frontend/window ./internal/frontend/session -run 'TestStartup|TestBridge'
go test ./internal/architecture
```

Los archivos terminados en `_test.go` contienen ejemplos ejecutables. Para probar todo el programa desde la raíz, usa `go test ./...`. Para compilar la edición nativa con sus recursos, sigue la [guía de desarrollo](development.md).

La carpeta `bin` contiene resultados de compilación y no se versiona. Los cambios se hacen en el código fuente y se aplican al volver a compilar.
