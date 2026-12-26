# Arquitectura de Música Nativa Gio

El mapa siguiente describe el código de desarrollo posterior a Música Nativa 1.3.0: una sola edición Go/Gio, con cinco familias visuales.

El motor está escrito en Go y Gio es la única interfaz de escritorio. No hay frontend web, segunda entrada ni dependencias de esa edición.

## Capas

```mermaid
flowchart TD
    A[main.go · Gio] --> UI[internal/gioapp · interfaz nativa]
    UI -->|Comandos y snapshots| CORE[internal/core · servicio de biblioteca]
    CORE --> LIB[internal/library · etiquetas y metadatos]
    CORE --> STORE[internal/core/storage · persistencia]
    STORE --> SQL[(SQLite · perfil local)]
    CORE --> AUDIO[internal/core/audio · PCM, WASAPI y DSP]
    CORE --> SMTC[Controles multimedia de Windows]
    CORE --> LRC[LRCLIB · consultas explícitas]
    UI --> GEOM[internal/gioapp/geometry · geometría pura]
    UI --> IDENT[internal/themes/identity · fuentes e iconos]
    IDENT --> FAMILY[internal/themes/family · IDs persistentes]
    CORE --> FAMILY
    IDENT --> ICON[internal/lucideicons · IconVG]
    UI --> ICON
    UI --> UPDATE[internal/updater · GitHub y rollback]
    UPDATE --> STORE
    STORE --> CATALOG[internal/themes/catalog · paletas]
    UI --> ANIM[internal/gioapp/animation · política de movimiento]
```

| Ruta | Responsabilidad |
| --- | --- |
| `main.go` | Única entrada de Música Nativa, inicia Gio. |
| `internal/core/` | Servicio: coordinación de biblioteca, reproducción, cola, historial, letras, SMTC y contrato público de la interfaz. |
| `internal/core/audio/` | Motor PCM, decodificación, WASAPI, ecualizador DSP y pruebas; no depende de SQLite ni de Gio. |
| `internal/core/storage/` | SQLite, migraciones, datos de catálogo, letras, listas, historial, preferencias, temas y copia consistente de perfil. No importa el servicio. |
| `internal/core/artwork/` | Validación de data URL y rutas de carátulas compartidas entre persistencia y transporte. |
| `internal/gioapp/` | Composición de UI, navegación, vistas con estado compartido, controles, cachés, paneles flotantes y presentación del actualizador. |
| `internal/gioapp/geometry/` | Geometría responsiva pura; solo biblioteca estándar. |
| `internal/gioapp/animation/` | Política común para detener movimiento fuera de escena, sin reproducción o en modo reducido. |
| `internal/themes/` | Modelo, catálogo y cinco familias visuales. Cada familia posee sus paletas; en `gio/` están identidad, fuentes/licencias y geometría específica. |
| `internal/themes/identity/` | Registro por familia; resuelve identidad sin depender de core o del estado de UI. |
| `internal/themes/visual/` | Contrato común de tipo de letra, pesos y glifos; caché perezosa de fuentes. |
| `internal/updater/` | Protocolo HTTPS, manifiestos SHA-256, bloqueo, staging, reinicio y rollback. No depende de Gio ni de sus vistas. |
| `internal/themes/family/` | Identificadores persistentes compartidos sin dependencias de la interfaz o el motor. |
| `internal/library/` | Modelos de pistas, metadatos, escaneo y carátulas, independientes de la presentación. |
| `internal/branding/`, `internal/lucideicons/` | Marca compartida e iconos vectoriales; fuentes de recursos para Gio y herramientas. |
| `third_party/malgo/` | Dependencia parcheada y versionada con licencia, usada por el motor. |
| `internal/core/audio/testdata/audio/`, `internal/testsupport/` | Audio de prueba licenciado y generador de WAV silencioso; no son contenido de la biblioteca del usuario. |
| `cmd/`, `build/`, `scripts/` | Generadores de recursos, compilación, empaquetado, instalación y comprobaciones. |
| `.github/workflows/` | CI, candidatos de prueba y publicación explícita de releases. |
| `docs/` | Documentación de uso, arquitectura, diseño, pruebas y notas de versiones. |

## Interfaz Gio

- `app.go` abre la ventana y procesa los eventos de Gio. `app_setup.go` prepara los controles y canales, `app_state.go` agrupa el estado por función y `app_events.go` incorpora los resultados del motor. `app_navigation.go`, `app_input.go`, `app_probe.go` separan navegación, teclado y sondeo optativo. Los comandos de reproducción están en `player_actions.go` y la política de retención de portadas en `artwork_cache.go`.
- `bridge.go`: servicio de biblioteca, colas de comandos y resultados asíncronos. Los controladores de la UI encolan trabajo y responden a eventos, sin bloquearse leyendo archivos o consultando la red.
- `core_contract.go`: contrato compartido con `core/host_gio.go` y `core/queue_gio.go`. No se accede directamente a campos y locks internos del motor.
- `shell.go`, `shell_view.go`, `sidebar.go`, `header.go`: estructura principal y paneles. Los cálculos de tamaño y posición viven en `geometry/`, con pruebas colocadas junto a su implementación.
- `home_*`, `library_*`, `groups.go`, `track_table.go`, `related.go`: colección, búsqueda, agrupación, orden, tarjetas y detalles.
- `player_*`, `playback_*`, `now_playing.go`, `floating.go`, `queue_*`, `equalizer_view.go`: reproducción, herramientas y cola.
- `lyrics_*`, `theme_*`, `settings_*`, `system_views.go`: letras, temas, ajustes y diagnóstico.
- `design.go`, `aurora.go`, `widgets.go`, `artwork_loader.go`: tokens, componentes y caché de imágenes. `theme_identity.go` conecta la identidad al shaper; `internal/themes/identity/` no importa la UI ni SQLite. Los archivos `brutalista_*`, `terminal_*`, `mixtape_*` y `vaporwave_*` componen las vistas y escenas con estado de UI; sus recursos y cálculos específicos residen en internal/themes/<familia>/gio/.
- update_ui_windows.go: presentación y confirmación de actualizaciones. Protocolo, validación, bloqueo, helper y rollback residen en internal/updater/; la copia consistente del perfil en internal/core/storage/profile.go.

Las vistas reutilizan componentes, métricas y tokens. La geometría de tamaños y posiciones se prueba de forma aislada; los flujos de usuario se verifican con datos sintéticos, eventos de entrada y el renderer de Gio.

## Audio, catálogo y eventos

El motor decodifica audio en PCM y utiliza un búfer de dos segundos. El callback de salida lee el búfer de reproducción y el ecualizador procesa las muestras con el dispositivo WASAPI activo. La decodificación espera señales de consumo, reanudación o cancelación. Cuando no se está reproduciendo, se suspende el dispositivo sin destruir su configuración; cualquier reanudación despierta la salida. El modo compartido y exclusivo conservan la misma lógica de biblioteca.

Las operaciones de cola se gestionan bajo los locks del servicio. Gio utiliza `NativeQueueSnapshotChanged` para no copiar la lista completa cuando una acción, como cambiar el volumen, no modifica su estado. La arquitectura evita que tareas de UI gestionen directamente el dispositivo o sus goroutines.

SQLite almacena pistas, referencias de carátulas, listas, preferencias, temas, letras e historial. Las canciones siguen en sus rutas originales. Las búsquedas de letras usan el servicio de biblioteca, validan coincidencias y protegen las letras manuales. Los metadatos de pista se publican en Windows mediante SMTC para aplicaciones y teclas multimedia compatibles.

### Modelo persistente

`internal/core/storage/store.go` conserva la conexión SQLite y su ciclo de vida. El resto está organizado por responsabilidad, en el paquete storage, que no importa el servicio ni la interfaz; storage_bridge.go preserva los contratos públicos de core:

- `store_schema.go`: migraciones de esquema y normalización de imágenes.
- `store_catalog.go`, `store_artwork.go`, `store_playlists.go`, `store_lyrics.go`, `store_preferences.go`, `store_themes.go`: operaciones de persistencia por dominio.
- `scan_controller.go` controla el inicio, la cancelación y el reinicio del escaneo.
- `libraryservice.go` coordina el servicio y su ciclo de vida. `service_scan.go`, `service_catalog.go`, `service_playback.go`, `service_audio_settings.go`, `service_themes.go`, `service_events.go`: orquestación por responsabilidad. La API pública y las etiquetas JSON no cambian.

La UI recibe los modelos mediante el servicio; no ejecuta SQL directamente.

| Tabla | Contenido |
| --- | --- |
| `tracks`, `folders` | Identidad de las pistas y rutas de las carpetas registradas; estado de catálogo, metadatos y referencia a carátula. |
| `artwork` | Imágenes deduplicadas por identificador; las portadas y fondos se referencian desde las tablas correspondientes. |
| `playlists`, `playlist_tracks` | Listas y sus pistas/orden. |
| `preferences`, `themes` | Preferencias y temas con colores, identificador e imagen de fondo opcional. |
| `plays` | Historial de escucha local. |
| `lyrics` | Letras guardadas y resultados de búsqueda asociados a la identidad de pista. |

Los modelos de bibliotecas y carátulas residen en `internal/library`; el contrato de servicio mantiene esa fuente única para la interfaz nativa. Los recorridos de actualización y migración evitan sobrescribir la base de datos de destino al importar un perfil distinto.

## Rendimiento y diseño extensible

- Un trabajador asíncrono decodifica cada original por lote de solicitudes de la misma carátula, mantiene resoluciones independientes y las entrega a la UI sin bloquear el render.
- La caché está acotada por tamaño; no guarda originales de alta resolución adicionales. Los tres pesos tipográficos utilizados se cargan explícitamente.
- Inicio, biblioteca y paneles se actualizan cuando cambia su estado. Las listas muestran elementos visibles, se liberan agrupaciones que ya no se usan y el renderizado está ligado a eventos.
- Los degradados Aurora son estáticos, ligeros y nativos. No se emplea un temporizador permanente de animación.

En la release 1.2.0 el modelo `Theme` combina colores, nombre e imagen. En 1.3.0, `Design` separa familia visual de paleta: Estándar, Brutalista, Terminal, Mixtape y Vaporwave. Cada familia conserva sus paletas y última selección, fuentes y glifos dentro de la carpeta de su propia familia, y escenas nativas ligeras. La geometría común no depende del motor o del renderer; `TestNativeArchitectureBoundaries` comprueba estas fronteras. Kawaii y Cyberpunk quedan aplazados.

## Datos locales y actualizaciones

| Edición | Datos | Instalación habitual por usuario |
| --- | --- | --- |
| Gio | `%APPDATA%\MusicaNativaGio\library.db` | `%LOCALAPPDATA%\Programs\Musica Nativa Gio` |
| Perfil histórico | `%APPDATA%\MusicaNativa\library.db` | Solo se conserva la importación explícita; no se modifica. |

Gio toma un lock de perfil para impedir que varias instancias escriban en la misma base. Su actualizador valida la instalación y el candidato, descarga solo activos de su canal oficial, conserva un snapshot SQLite y el binario anterior, y exige un primer frame saludable antes de confirmar el reemplazo. Una comprobación en segundo plano ocurre una vez después del arranque sano de 1.2.0. La aplicación no se reinstala sin confirmación. [Detalles y recuperación](native/install-update.md).

## Verificación

La guía operativa de [desarrollo](development.md) contiene comandos de compilación, pruebas, perfiles sintéticos y configuración de CI. Los [resultados de rendimiento](performance/README.md) distinguen entre medidas de CPU, memoria privada y residencia física, y la [verificación de 1.2.0](releases/verification-1.2.0.md) documenta la actualización real publicada.

La reorganización histórica del 25 de diciembre redujo la raíz de 111 archivos Go a dos entradas. El desarrollo posterior elimina la segunda. Se redujo duplicación de datos en Gio sin sustituir el motor. Los informes históricos y las versiones de código anteriores siguen recuperables desde Git.

## Cierre de la reorganización local (26-12-2026)

- `store.go`: de 727 líneas no vacías a 30; 49 declaraciones distribuidas en ocho archivos por dominio. `libraryservice.go`: de 727 a 123 líneas no vacías, 57 declaraciones en siete archivos. `app.go`: de 753 a 311 líneas no vacías, 12 declaraciones en seis archivos; composición separada de navegación, entrada, sondeos y cachés. Se conservaron los cuerpos de las declaraciones, tipos, funciones públicas y campos JSON.
- Las pruebas puras de geometría y fuentes acompañan a sus respectivos paquetes. Una prueba de fronteras impide dependencias de geometría hacia UI o motor y de identidad hacia persistencia.
- `go test -tags gio ./...`, `go vet -tags gio ./...`, `go test ./...`, `go vet ./...`, grafo Gio sin Wails y compilación Windows correctos. Se generaron 272 capturas sintéticas de todas las familias; al comparar 156 capturas comunes con el candidato anterior, 145 fueron idénticas byte a byte; la diferencia máxima de las restantes fue 0,027 % de píxeles. Se comprobaron navegación y reproducción/pausa con audio silencioso en un perfil temporal.
- `bin/` conserva únicamente `musica-nativa-gio.exe` como ejecutable de desarrollo vigente. Se archivaron 17 compilaciones históricas (317,27 MiB, sin eliminarlas) bajo `bin/archive/`, con manifiesto SHA-256. No se reemplazó el instalador oficial ni se publicó un release.
- El ejecutable reorganizado abrió el perfil real con la paleta Menta y lila previa; 177 pistas, 77 portadas, 166 letras y 206 reproducciones conservadas, SQLite quick_check correcto antes y después. Se creó respaldo antes de sustituir la compilación local.

## Regla para ampliar el proyecto

La carpeta [themes](../internal/themes/README.md) concentra los recursos de cada familia. No se crean paquetes vacíos por pantalla: las vistas con receptor `*ui` siguen en `gioapp` hasta que tengan un contrato autónomo de presentación. Separarlas mecánicamente obligaría a exponer el estado mutable o duplicar controles. La misma regla aplica a los métodos coordinadores de `LibraryService`. Los paquetes de geometría, audio, almacenamiento y actualizador tienen fronteras propias comprobadas automáticamente. Ningún cambio de estructura altera IDs, esquema SQL, perfil, paletas, escalado de imágenes ni actualización de la edición instalada.

### Verificación de la segunda reorganización (26 dic 2026)

- Compilación y pruebas de Gio y Wails: correctas; go vet de ambas ediciones sin incidencias.
- 272 capturas sintéticas de regresión (1600×900 y 900×560): 247 idénticas byte a byte; la mayor variación de píxeles fue 0,40 %. No se cambió ningún algoritmo de los layouts.
- Prueba del ejecutable con una copia aislada de 12 WAV silenciosos: navegación por ocho vistas en las cinco familias, cuatro escenas y reproducción, pausa y cola correctas.
- Recorrido idéntico por las cinco familias antes y después: memoria privada reproduciendo 248,32 frente a 247,77 MiB; en pausa 248,36 frente a 247,77 MiB. CPU reproduciendo 6,24 frente a 5,62 % de un núcleo; en pausa 0,31 frente a 0 %. Muestras de cinco segundos, una ejecución por compilación; no representan una medición de batería ni una mejora estadísticamente demostrada. El recorrido acumula fuentes y recursos de cinco familias y no equivale al consumo de inicio con un solo tema.

La edición instalada y sus datos no se reemplazaron en esa prueba histórica. En el código actual solo queda main.go, con Gio. Las vistas con
receptor compartido permanecen en gioapp hasta una revisión de su contrato;
no se crean paquetes vacíos o wrappers que solo aparenten modularidad.

### Edición única Gio (desarrollo posterior a 1.3.0)

Se retiraron la segunda entrada, los bindings y frontend web, herramientas de
empaquetado y dependencias de la antigua edición. El actualizador conserva sus
nombres de activos y rutas de instalación para seguir aceptando actualizaciones
desde Gio 1.3.0. También se conserva la importación explícita del perfil
histórico, sin alterar sus datos.

Validación local: paquete nativo y manifiesto de dos ejecutables comprobados,
instalación/reinstalación/desinstalación aisladas, pruebas y go vet del proyecto,
modo de diagnóstico, 272 capturas sintéticas y ningún módulo ni import de
Wails en el grafo. No se publicó una versión nueva.
