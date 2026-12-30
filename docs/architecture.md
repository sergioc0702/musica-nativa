# Arquitectura de Música Nativa

El frontend y el backend son paquetes Go independientes dentro de un ejecutable de Windows. [main.go](../main.go) conecta los dos a través de interfaces. La comunicación entre la ventana y el reproductor ocurre en memoria y funciona sin abrir puertos.

## Mapa de dependencias

```mermaid
flowchart TD
    Main[main.go] --> UI[internal/frontend]
    Main --> BE[internal/backend]
    Main --> UP[backend/updater]
    UI --> W[frontend/window]
    W --> V[frontend/library · player · lyrics · settings · appearance]
    V --> U[frontend/ui]
    U --> B[frontend/session]
    B --> C[internal/contract]
    BE --> C
    UP --> C
    C --> D[internal/domain]
    BE --> P[backend/playback]
    BE --> L[backend/catalog]
    BE --> E[backend/lyrics · appearance]
    P --> A[audio · WASAPI]
    P --> Q[queue · orden y posición]
    L --> F[scanner · archivos y etiquetas]
    A --> AF[audiofile · MP3, WAV y FLAC]
    F --> AF
    L --> S[storage · SQLite]
    P --> S
    E --> S
    UP --> S
```

Las flechas muestran las principales dependencias. Los archivos de entrada conectan los [paquetes del frontend](../internal/frontend/README.md) y los [servicios del backend](../internal/backend/README.md). El backend comunica cambios mediante la interfaz `Events` que implementa la ventana. Las pruebas de [arquitectura](../internal/architecture/layers_test.go) detectan importaciones entre capas incompatibles.

| Si necesitas cambiar… | Empieza aquí |
| --- | --- |
| La ventana, atajos, temas visuales, listas o paneles | [Frontend](../internal/frontend/README.md) |
| Las operaciones disponibles y los datos intercambiados | [Contrato](../internal/contract/README.md) |
| El catálogo, sonido, escaneo, persistencia o actualizaciones | [Backend](../internal/backend/README.md) |
| Reglas de búsqueda, tiempos de letras, tipos y paletas | [Dominio](../internal/domain/README.md) |
| La creación del ejecutable, recursos e instalador | [Desarrollo](development.md) |

## Arranque, cambios y cierre

1. [main.go](../main.go) gestiona las opciones especiales y el bloqueo de perfil. Entrega a `frontend.Run` una función para abrir la sesión y un cliente de actualizaciones.
2. [session/bridge.go](../internal/frontend/session/bridge.go) abre la sesión en segundo plano. [OpenProfile](../internal/backend/profile.go) localiza la base de datos y construye el servicio. [Start](../internal/backend/service.go) restaura preferencias, arranca el escaneo y activa los servicios de audio y controles multimedia.
3. `AppState` contiene una vista inicial del catálogo. [TracksAndFolders](../internal/backend/storage/store_catalog.go) devuelve las pistas y las mismas carpetas que usó para filtrarlas. Si falla la apertura, [window/frame.go](../internal/frontend/window/frame.go) presenta el error. Si funciona, [window/events.go](../internal/frontend/window/events.go) actualiza los controles de la ventana.
4. El puente serializa las órdenes y las lecturas completas del catálogo. Si la cola está llena, [State.Send](../internal/frontend/ui/commands.go) devuelve `false` para que la vista conserve su estado. `ScanChanged` y `HistoryChanged` conservan el resultado más reciente. `DevicesChanged` solicita una nueva lectura y `PlaybackChanged` pide otro cuadro. El trabajador de carátulas decodifica cada original una vez por lote y entrega las miniaturas al frontend.
5. Al cerrar se cancela el contexto, se espera al trabajador de carátulas y se cierra la sesión. El backend detiene los trabajos de letras, eventos y escaneo antes de liberar el reproductor y SQLite.

## Reproducción y biblioteca

La pantalla entrega la lista y la posición seleccionada a [PlaySelection](../internal/backend/playback/selection.go). El backend filtra las pistas no disponibles y conserva la posición de cada repetición. Una selección que no se puede abrir deja intacta la cola anterior. Los botones de la ventana principal y los paneles flotantes usan los mismos métodos del ecualizador.

[queue](../internal/backend/queue/) mantiene el orden normal, el aleatorio y el cursor. El reproductor protege las operaciones sobre la cola con un mutex. `QueueSnapshotChanged` evita copiar la lista por cada cambio de volumen. Al quitar una carpeta, `PruneCatalog` devuelve las pistas visibles y `Retain` ajusta los dos órdenes. Si se retira la pista que suena, puede terminar y continuar desde la posición que ocupaba.

El [motor de audio](../internal/backend/audio/) decodifica a PCM, prepara un búfer de dos segundos y utiliza WASAPI en modo compartido o exclusivo. El dispositivo en reposo puede suspenderse sin perder su configuración. Windows controla la sesión multimedia a través de SMTC. [Cómo leer el código](leer-el-codigo.md) recorre estas funciones desde el clic inicial.

El [escáner](../internal/backend/scanner/scan.go) recorre las carpetas y comunica cada pista encontrada. [catalog/scan.go](../internal/backend/catalog/scan.go) guarda en lotes de hasta 200 las pistas nuevas, modificadas o que vuelven a estar disponibles. Los archivos musicales permanecen en sus rutas originales.

## Datos persistentes

[storage](../internal/backend/storage/) concentra las consultas, migraciones y copias de perfil. Los cambios de tema se reflejan al recargar el estado de la aplicación. Guardar un tema devuelve la paleta guardada y eliminarlo solo informa de posibles errores. El esquema SQLite se conserva.

| Tabla | Contenido |
| --- | --- |
| `tracks`, `folders` | Identidad de las pistas y rutas de las carpetas registradas; estado de catálogo, metadatos y referencia a carátula. |
| `artwork` | Imágenes deduplicadas por identificador; las portadas y fondos se referencian desde las tablas correspondientes. |
| `playlists`, `playlist_tracks` | Listas y sus pistas/orden. |
| `preferences`, `themes` | Preferencias y temas con colores, identificador e imagen de fondo opcional. |
| `plays` | Historial de escucha local. |
| `lyrics` | Letras guardadas y resultados de búsqueda asociados a la identidad de pista. |

## Presentación y temas

Los identificadores y paletas se mantienen en [domain/themes](../internal/domain/themes/README.md). Las fuentes, licencias y recursos de cada familia se encuentran en [frontend/themes](../internal/frontend/themes/). La geometría que comparten las vistas se calcula en [frontend/geometry](../internal/frontend/geometry/). El editor usa [ValidateDraft](../internal/domain/themes/validate.go) y solicita al backend la validación y lectura de imágenes locales.

La pantalla de actualizaciones mantiene su propio [estado de confirmación](../internal/frontend/updates/session.go). La descarga y la comprobación de activos pertenecen al [actualizador](../internal/backend/updater/).

## Datos locales y actualizaciones

| Edición | Datos | Instalación habitual por usuario |
| --- | --- | --- |
| Gio | `%APPDATA%\MusicaNativaGio\library.db` | `%LOCALAPPDATA%\Programs\Musica Nativa Gio` |
| Perfil histórico | `%APPDATA%\MusicaNativa\library.db` | Solo se conserva la importación explícita; no se modifica. |

El arranque toma un bloqueo de perfil para impedir que varias instancias escriban en la misma base. Su actualizador valida la instalación y el candidato, descarga solo activos de su canal oficial, conserva una copia coherente de SQLite y el binario anterior, y exige una primera pantalla operativa antes de confirmar el reemplazo. Una comprobación en segundo plano ocurre una vez después del arranque de la copia instalada. La aplicación no se reinstala sin confirmación. [Detalles y recuperación](native/install-update.md).

## Verificación

La guía operativa de [desarrollo](development.md) contiene comandos de compilación, pruebas, perfiles sintéticos y configuración de CI. Los [resultados de rendimiento](performance/README.md) distinguen entre medidas de CPU, memoria privada y residencia física, y la [verificación de 1.2.0](releases/verification-1.2.0.md) documenta la actualización real publicada.

Para las decisiones y rutas de versiones anteriores, consulta el [registro histórico](history/reorganizacion-2026-12-26.md).
