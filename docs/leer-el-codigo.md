# Cómo leer Música Nativa

Empieza en [main_gio.go](../main_gio.go). Su única llamada, `gioapp.Run()`, abre la edición nativa. En [app.go](../internal/gioapp/app.go), busca `func Run()`. Ahí se crea la ventana y se inicia el puente que comunica la pantalla con el reproductor.

La ventana se reparte entre tres archivos. [app_setup.go](../internal/gioapp/app_setup.go) prepara los controles, [app_state.go](../internal/gioapp/app_state.go) agrupa lo que recuerda cada sección y [app_events.go](../internal/gioapp/app_events.go) actualiza esos datos cuando llegan resultados del motor.

En Go, los archivos de una carpeta que declaran el mismo `package` trabajan juntos. Por eso puedes encontrar la estructura `AudioPlayer` en un archivo y sus funciones en otros. En `func (p *AudioPlayer) Play(...)`, la letra `p` representa al reproductor sobre el que se ejecuta la acción.

## Sigue una canción desde la biblioteca

1. **Seleccionas una fila.** En [player_actions.go](../internal/gioapp/player_actions.go), busca `play(i int)`. La pantalla toma las canciones disponibles, prepara su orden y envía el identificador de la que elegiste.
2. **La orden llega al núcleo.** En [bridge.go](../internal/gioapp/bridge.go), `send` entrega el trabajo a `run`. Así la ventana puede seguir respondiendo mientras se procesa la orden.
3. **El núcleo localiza el archivo.** En [service_playback.go](../internal/core/service_playback.go), `PlayTrack` busca la canción por su identificador y comprueba que esté disponible. Busca `s.player.Play` para ver dónde pasa la ruta al motor.
4. **El motor lee el archivo.** En [audio.go](../internal/core/audio/audio.go), `Play` llama a `playAt`. En [decoder.go](../internal/core/audio/decoder.go), `openAudio` elige el lector de MP3, WAV o FLAC y `decode` prepara el sonido.
5. **Windows pide sonido en bloques.** [pcm_ring.go](../internal/core/audio/pcm_ring.go) guarda temporalmente las muestras. [render.go](../internal/core/audio/render.go) las extrae, aplica el ecualizador y el volumen y entrega el bloque al dispositivo configurado en [output.go](../internal/core/audio/output.go).

Para comprobar el último paso sin emitir sonido, abre [render_test.go](../internal/core/audio/render_test.go). La prueba simula que queda un solo cuadro de sonido y Windows pide dos. El segundo debe quedar en silencio.

```powershell
go test ./internal/core/audio -run TestRenderLastFrameThenSilence -v
```

## Dónde cambiar cada cosa

| Quiero cambiar… | Empieza aquí |
| --- | --- |
| Los botones del reproductor | [Vista](../internal/gioapp/player_view.go) y [acciones](../internal/gioapp/player_actions.go) |
| El orden de reproducción | [Cola](../internal/core/queue.go) |
| La detección de canciones | [Escaneo](../internal/core/service_scan.go) y [lectura de archivos](../internal/library/) |
| Qué pasa al cambiar las carpetas mientras se buscan canciones | [Controlador de escaneo](../internal/core/scan_controller.go) |
| Los datos que se guardan al cerrar | [Almacenamiento SQLite](../internal/core/storage/) |
| Los colores de una familia visual | [Familias de temas](../internal/themes/) y [catálogo](../internal/themes/catalog/) |
| El espacio entre elementos | [Geometría de las pantallas](../internal/gioapp/geometry/) |
| Las bandas del ecualizador | [Procesamiento del sonido](../internal/core/audio/equalizer.go) |

Los archivos terminados en `_test.go` contienen ejemplos ejecutables. Para probar todo el programa desde la raíz, usa `go test ./...`. Para compilar la edición nativa con sus recursos, sigue la [guía de desarrollo](development.md).

La [edición Wails](legacy-wails.md) tiene su propia entrada en [main.go](../main.go) y sus pantallas en [frontend/src](../frontend/src/). Solo se selecciona con la etiqueta `wails`. Las carpetas `bin`, `frontend/dist` y `frontend/node_modules` contienen resultados de compilación o dependencias. Los cambios hechos allí pueden perderse al volver a compilar.
