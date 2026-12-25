# Arquitectura de Música Nativa

El motor se mantiene en Go. La edición principal usa Gio; Wails conserva su propio punto de entrada, frontend y canal de compatibilidad. No se comparten perfiles activos ni se incorpora WebView2 a Gio.

## Estructura y responsabilidades

| Ruta | Responsabilidad |
| --- | --- |
| `main_gio.go` / `main.go` | Entradas mínimas seleccionadas por el tag `gio`; la segunda incorpora `frontend/dist` para Wails. |
| `internal/core/` | Motor: audio WASAPI, ecualizador, cola, SQLite, servicio de biblioteca, metadatos, historial, letras LRCLIB/LRC, SMTC, versión y compatibilidad Wails. Sus pruebas acceden a internals del motor sin depender de Gio. |
| `internal/gioapp/` | Interfaz nativa: ciclo de eventos (`app.go`), comunicación asíncrona (`bridge.go`), contrato de datos (`core_contract.go`), navegación y vistas por función. Los nombres de archivos indican su dominio: `home_*`, `library_*`, `player_*`, `lyrics_*`, `theme_*`, `settings_*`, `update_*`. |
| `internal/library/` | Lectura de etiquetas, archivos y carátulas; modelos de pistas independientes del renderizado. |
| `internal/branding/`, `internal/lucideicons/` | Única fuente de imagen de marca e iconos vectoriales; reutilizados por Gio y generadores. |
| `internal/core/testdata/audio/`, `internal/testsupport/` | Archivos de prueba con sus avisos y generador de WAV silencioso; sin dependencia en ejecución normal. |
| `frontend/` | Interfaz web de compatibilidad Wails, con bindings generados para `internal/core`. |
| `cmd/`, `build/`, `scripts/` | Generadores, recursos de compilación, empaquetado e instalación. Los comandos existentes se ejecutan desde la raíz. |
| `docs/native/design/`, `docs/performance/`, `docs/releases/` | Diseño vigente, resultados cuantitativos y notas de versión respectivamente. |
| `third_party/malgo/`, `.github/workflows/` | Dependencia de audio parcheada con licencia; CI de ambas ediciones y publicación explícita. |

## Dependencias y flujo de datos

```text
main_gio.go → internal/gioapp → internal/core → internal/library
main.go     → internal/core (host Wails) → frontend/dist (embebido desde main)
```

Gio usa el servicio mediante un contrato explícito (`core/host_gio.go` y `core/queue_gio.go`). La interfaz no modifica directamente los locks, el dispositivo WASAPI, la cola interna ni el cliente de red: envía comandos al worker (`bridge.go`). Los cambios en el motor devuelven modelos compartidos; no existen copias distintas del modelo en Gio y Wails. Las carátulas se decodifican en un trabajador asíncrono por lotes de identificador, con caché acotada; la interfaz carga únicamente tres variantes tipográficas. Los repintados permanecen ligados a eventos, no a un temporizador continuo.

Las funciones de orden y rollback de cola están en el motor. Los renderizados, la disposición responsiva y las interacciones están en Gio. Las pruebas gráficas usan estados sintéticos a través del mismo contrato, sin acceder a campos privados del reproductor ni abrir un dispositivo de audio real. Las pruebas de integración usan bibliotecas temporales y audio silencioso.

## Compilación y verificación

Desde la raíz:

```powershell
# Gio: no requiere npm ni Wails CLI
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/build-native.ps1
go test -tags gio ./...
go vet -tags gio ./...

# Pruebas específicas de cada módulo
go test -tags gio ./internal/gioapp -run TestNativeRelated
go test -tags gio ./internal/core

# Wails: conservar el frontend de compatibilidad
npm --prefix frontend ci
wails3 generate bindings -f '-tags production' -clean=true -ts
npm --prefix frontend run build
npm --prefix frontend test
go test ./...
go vet ./...
```

`MN_GIO_PROBE=1` habilita la interfaz de diagnóstico por stdin para pruebas aisladas; `MN_GIO_BENCH_ISOLATE_INPUT=1` solo tiene efecto con el probe. La prueba visual `TestNativeVisualFixture` acepta `MN_GIO_RENDER_DIR` y renderiza datos sintéticos; no consulta la biblioteca personal.

La versión de ambas ediciones reside en `internal/core/version.go`; los scripts y CI leen esa misma fuente. Los comandos y los nombres de los ejecutables/instaladores se mantienen. La importación de Wails a Gio es explícita y no sobrescribe un perfil existente. No se publica ni actualiza una release simplemente por reorganizar fuentes.

Consulta [instalación y actualización](native/install-update.md), [compatibilidad Wails](legacy-wails.md) y [rendimiento](performance/gio-candidato-integrado.md). Las notas históricas conservan los resultados originales; los nombres de archivos previos se corresponden con el historial Git.

## Verificación de la reorganización (25-12-2026)

- Se redujo la raíz de 111 archivos Go a dos entradas. `go mod tidy` reclasificó dependencias directas sin cambiar versiones.
- Compilar Gio mediante el script oficial, comprobar que su grafo no incluye Wails, instalar/reinstalar/desinstalar en un directorio temporal y navegar 30 vistas con una biblioteca sintética: correcto.
- 116 capturas se renderizaron a dos resoluciones; 109 coinciden byte a byte con las anteriores, incluyendo Inicio, Canciones, recomendaciones y ventanas flotantes. Las capturas restantes incluyen la hora de comprobación de actualizaciones y una diferencia de rasterizado menor; no se han rediseñado las vistas.
- Wails generó las mismas 41 operaciones de servicio desde el nuevo paquete; compilación con recursos Windows, pruebas Go y 59 pruebas frontend correctas. No se ha instalado ni publicado una versión Wails nueva.
