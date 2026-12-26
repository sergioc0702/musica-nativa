# Desarrollo, pruebas y publicación

Guía para contribuir a Música Nativa 1.3.0. La rama `master` mantiene el código de ambas ediciones. Las releases publicadas apuntan a una etiqueta estable y sus binarios se generan en CI.

## Entorno de desarrollo

| Componente | Gio | Wails de compatibilidad |
| --- | --- | --- |
| Windows 10/11 x64 | Sí | Sí |
| Go | 1.26.0 según `go.mod` | 1.26.0 |
| GCC MinGW-w64 (UCRT64), CGO | Sí | Sí |
| PowerShell | Sí | Sí |
| Node.js/npm y Wails CLI | No | Node.js 22 y Wails 3.1.0 (CI) |
| WebView2 Runtime | No | Sí |

Clona el repositorio y ejecuta los comandos desde su raíz:

```powershell
git clone https://github.com/sergioc0702/musica-nativa.git
Set-Location musica-nativa
go version
gcc --version
```

## Compilar y ejecutar Gio

Gio es la opción predeterminada. Con Go y GCC configurados, usa `go build .` para una compilación rápida. Si tienes Task, `task build` prepara el ejecutable con recursos y `task package` genera el instalador. Los comandos antiguos con `-tags gio` siguen funcionando. Para Wails usa [las tareas de compatibilidad](legacy-wails.md).

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/build-native.ps1
.\bin\musica-nativa-gio.exe
```

El script ejecuta pruebas Go y `go vet`, genera los recursos de Windows, compila con CGO/Windows amd64 y comprueba que el grafo no incluye Wails. El resultado normal es `bin/musica-nativa-gio.exe`. Puedes usar `-Output C:\ruta\candidato.exe` para compilar sin reemplazar una copia abierta. `-SkipTests` solo es adecuado si ya verificaste exactamente el mismo código.

Los candidatos anteriores pueden archivarse con `scripts/archive-native-builds.ps1 -WhatIf` (vista previa) o sin `-WhatIf` para moverlos a `bin/archive/<fecha>/`, con un manifiesto SHA-256. No se borran binarios y no se mueve una aplicación abierta. Se conserva `musica-nativa-gio.exe` por defecto.

Para evitar que una copia de desarrollo use el perfil de la instalación, configura un `APPDATA` diferente **solo en el proceso de prueba**, o usa las pruebas automatizadas con bibliotecas temporales. Nunca borres ni sobrescribas la biblioteca personal para obtener resultados de rendimiento.

## Pruebas

```powershell
# Edición nativa y motor
go test ./...
go vet ./...
go test ./internal/gioapp -run TestNativeUpdate -count=1
go test ./internal/core

# Instalación, reinstalación y desinstalación con un perfil de prueba
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/test-native-install.ps1 -Executable bin/musica-nativa-gio.exe
```

La prueba de recursos visuales renderiza un catálogo sintético, sin consultar el usuario ni generar capturas personales:

```powershell
$env:MN_GIO_RENDER_DIR = "$env:TEMP\musica-nativa-visual"
go test -tags gio -run '^TestNativeVisualFixture$' -count=1 ./internal/gioapp
Remove-Item Env:MN_GIO_RENDER_DIR
```

La prueba real SMTC requiere una sesión interactiva de Windows con audio disponible; utiliza WAV silenciosos:

```powershell
$env:MUSICA_NATIVA_SMTC_TEST = '1'
go test -tags gio -run '^TestWindowsMediaSessionEndToEnd$' -count=1 -v ./internal/core
Remove-Item Env:MUSICA_NATIVA_SMTC_TEST
```

Para verificar la compatibilidad Wails sin instalarla:

```powershell
npm --prefix frontend ci
wails3 generate bindings -f '-tags wails,production' -clean=true -ts
npm --prefix frontend run build
npm --prefix frontend test
go test -tags wails ./...
go vet -tags wails ./...
```

El ejecutable Wails incorpora `frontend/dist` y no compila sin los recursos frontend generados. Las pruebas normales de Gio no dependen de esos recursos.

## Instrumentación y rendimiento

`MN_GIO_PROBE=1` habilita el protocolo de diagnóstico por stdin, solo para pruebas de desarrollo con un perfil sintético separado. `MN_GIO_BENCH_ISOLATE_INPUT=1` inhibe la entrada manual cuando el probe está activo. Una copia ejecutada en ese modo no realiza la búsqueda automática del canal de actualización.

Para capturas de heap de Go:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/build-native.ps1 -MemoryProbe -Output "$env:TEMP\musica-nativa-memprobe.exe"
go test -tags gio,gio_memprobe ./internal/gioapp
```

El tag `gio_memprobe` habilita los comandos `memory` y `heap` del probe. Solo una captura de heap explícita puede forzar el recolector; el binario de producción no compila ese perfilador ni modifica el conjunto de trabajo de Windows. Nunca empaquetes este binario como release.

Consulta [metodología y resultados](performance/README.md) antes de comparar métricas o establecer un objetivo de rendimiento.

## Empaquetar y verificar localmente

Con la versión correcta declarada en el código:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/build-native.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/prepare-native-release.ps1 -Version 1.3.0 -SkipBuild
```

Los resultados aparecen en `bin/native-releases/v1.3.0/`. El script no sobrescribe un conjunto terminado. Para Wails, `scripts/prepare-release.ps1 -Version 1.3.0` prepara `bin/releases/v1.3.0/`; requiere Wails CLI y recursos frontend. `scripts/verify-release-assets.ps1 -Version 1.3.0` comprueba los dos conjuntos.

La creación de archivos locales no publica nada en GitHub.

## Publicar una nueva versión estable

Esta operación se realiza solo al decidir publicar una nueva versión. No alteres una etiqueta o release publicada para sustituir binarios.

1. Incrementa la versión semántica con `scripts/set-version.ps1 -Version X.Y.Z`. Sincroniza `internal/core/version.go`, `build/config.yml` y `scripts/install.ps1`.
2. Actualiza notas `docs/releases/vX.Y.Z.md`, guías vigentes y README. Las notas comprenden cambios, límites y ruta de actualización.
3. Ejecuta pruebas de Gio, Wails y el instalador aislado. Revisa los cambios y valida `git diff --check`.
4. Integra la rama en `master` sin reescribir su historial. El workflow se activa con un commit de `master` cuyo mensaje exacto es `Release vX.Y.Z`, **o** mediante una etiqueta `vX.Y.Z` que coincida con la versión del código. Elige un solo mecanismo para evitar dos publicaciones concurrentes.
5. Comprueba el resultado de GitHub Actions y verifica los seis activos del release; descarga y compara los cuatro hashes de los binarios contra los dos manifiestos. Confirma que el tag apunta al commit probado.
6. Prueba el actualizador desde la versión instalada anterior y verifica que se preserva la base de datos, que el binario coincide con el SHA publicado y que el nuevo arranque saludable se confirma.

En los pushes ordinarios de `master` que ejecutan CI, el workflow compila y conserva artefactos durante 14 días, sin crear un release. En commits estrictamente documentales, `[skip ci]` evita repetir una compilación sin cambios de código. El workflow de candidato manual/PR de Gio también genera artefactos sin publicarlos. Los builds de CI se originan en `.github/workflows/release.yml` y `.github/workflows/native-candidate.yml`.

La [verificación de la publicación 1.2.0](releases/verification-1.2.0.md) sirve como ejemplo del recorrido completo.

## Mantener el repositorio

- No versionar `bin/`, `.task/`, `frontend/node_modules/`, `frontend/dist/`, credenciales o perfiles privados. Se regeneran con los scripts.
- Conservar los tests, fixtures con licencia, archivos de dependencias, recursos generados necesarios para compilar y licencias originales.
- Mantener las guías actuales en `docs/` y los informes por versión como evidencia histórica. No presentar una medición de un candidato como un resultado universal.
- En cambios de UI, preferir componentes reutilizables, tokens semánticos y geometría comprobable. Las nuevas vistas deben conservar la navegación, los atajos y la ausencia de repintados continuos cuando no hay animación visible.
