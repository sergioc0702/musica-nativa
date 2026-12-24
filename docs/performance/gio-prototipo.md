# Música Nativa con Gio · experimento para Windows amd64

Base `v1.0.6`, commit `c23e9bbaa762fedcf3b42861c4d10cffa5d455e9`. Rama local `astra/gio-native-prototype`. No instalar este ejecutable encima de la versión estable.

## Dos entradas

Desde la raíz, en PowerShell con Go 1.26 y GCC para CGO, se puede compilar Gio sin Node ni frontend/dist.

```powershell
go test -tags gio ./...
go vet -tags gio ./...
go build -tags gio -ldflags "-H windowsgui" -o ../Musica-Nativa-Gio.exe .
go list -tags gio -deps . | Select-String 'wails|webview|gioui.org/app$'
```

El ejecutable abre un perfil propio en `%APPDATA%\MusicaNativaGio\library.db`. La primera apertura sin datos muestra una biblioteca vacía. Añadir música abre el selector de carpetas de Windows. Para una demostración aislada, ejecutar el lanzador de la carpeta del informe. La base usa el mismo esquema que la aplicación estable. Nunca usar una base activa a la vez en ambos procesos.

La compilación sin la etiqueta gio mantiene la ventana Wails, sus recursos, los diálogos y el actualizador. Con el frontend compilado se verifican con estos comandos.

```powershell
npm --prefix frontend test
go vet ./...
go test ./...
go build -o ../Wails-check.exe .
```

Gio v0.10.3 está declarado directamente en go.mod. Se utiliza bajo MIT (el módulo ofrece Unlicense OR MIT). Véase [licencia](gio-LICENSE.txt). Los iconos proceden de x/exp/shiny/materialdesign/icons y la fuente de gofont. La marca es una aproximación nativa. Revisar las licencias de distribución de todos los recursos antes de publicar.

## Frontera y recursos

- `host_wails.go` contiene los diálogos y el ciclo de vida de Wails. El servicio común recibe una función de emisión. El middleware de arte conserva su firma HTTP compatible. Se mantienen los eventos SMTC, el historial, la cola, la salida WASAPI, el ecualizador y las preferencias del servicio Go.
- `native_model.go` abre el perfil experimental y serializa las órdenes fuera del hilo gráfico. Otro trabajador lee las imágenes desde SQLite, limita la decodificación a 16 millones de píxeles y redimensiona la original. La caché FIFO conserva como máximo 81 entradas, una grande de hasta 640 px, 16 mosaicos de hasta 256 px y 64 miniaturas de hasta 96 px. El motor gráfico decide cuándo libera sus recursos. La lista de metadatos sigue completa en memoria.
- `native_app.go` controla la navegación, el filtrado y el ciclo de eventos. `native_view.go` y `native_widgets.go` dibujan con Gio, dp y sp. La lista virtual usa 128 identificadores reciclados. Las invalidaciones provienen de entradas, carátulas, órdenes y eventos de reproducción. El temporizador de reproducción compartido conserva su frecuencia original.
- Ctrl+K enfoca el buscador. Esc limpia la consulta. Inicio, Fin y las flechas cambian la selección. Intro reproduce y Espacio alterna la pausa. Los encabezados ordenan. El selector alterna el criterio.
- El modo de ensayo se activa solo con `MN_GIO_PROBE=1`, recibe órdenes por stdin y escribe una respuesta JSON después de entregar el frame. No abre puertos ni se activa en el lanzador normal.

## Qué falta

Inicio muestra una selección de álbumes. Canciones permite buscar, ordenar y reproducir. Álbumes y Artistas ordenan pistas, sin fichas dedicadas. Favoritos permite consultar los existentes. Faltan edición de favoritos y playlists, reordenar la cola, letras y editor LRC, editor de temas y fondos, ajustes de dispositivos y ecualizador avanzado, instalación de actualizaciones, paridad gráfica y accesibilidad completa. Playlists y Ajustes indican su estado pendiente. El tema guardado aporta colores. Falta revisar contraste de temas arbitrarios, DPI mixto, bibliotecas grandes, dispositivos reales y uso prolongado durante un juego. No habilitar publicación ni sustituir el binario estable con este experimento.
