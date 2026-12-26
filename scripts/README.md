# Scripts de Windows

Ejecuta los scripts desde la raíz del repositorio. Los resultados en `bin/` son locales y no se versionan. La [guía de desarrollo](../docs/development.md) describe el recorrido completo; la [guía de instalación](../docs/native/install-update.md) es para usuarios.

| Script / comando | Función |
| --- | --- |
| `build-native.ps1` | Pruebas unitarias, go vet, grafo Gio-only, recursos Windows y compilación en `bin/musica-nativa-gio.exe`. |
| `build-native.ps1 -SkipTests -Output <ruta>` | Compila un candidato sin sustituir una copia abierta. Usa SkipTests solamente tras verificar el mismo código. |
| `archive-native-builds.ps1 [-WhatIf]` | Archiva ejecutables de prueba inactivos en `bin/archive/` con manifiesto SHA-256; no elimina archivos ni toca la instalación o el perfil. |
| `build-native.ps1 -MemoryProbe -Output <ruta>` | Binario de diagnóstico con etiqueta `gio_memprobe`. No publicar en el canal estable. |
| `package-native.ps1 -SkipBuild` | Crea el instalador IExpress a partir de un ejecutable Gio compilado. |
| `install-native.ps1`, `uninstall-native.ps1` | Instalación y desinstalación por usuario de Gio. Conservan la biblioteca; su opción TestRoot se reserva para pruebas aisladas. |
| `test-native-install.ps1 -Executable <ruta>` | Prueba instalador, reinstalación, marcador, desinstalación y perfil sintético. |
| `prepare-native-release.ps1 -Version X.Y.Z` | Genera tres activos de Gio con un manifiesto SHA-256, sin publicar. `-SkipBuild` reutiliza una compilación existente. |
| `wails3 task legacy:dev`, `legacy:build`, `legacy:package` | Desarrollo, compilación y empaquetado de la edición Wails. |
| `package.ps1`, `install.ps1`, `uninstall.ps1` | Empaquetado e instalación/desinstalación del canal Wails. |
| `prepare-release.ps1 -Version X.Y.Z` | Genera tres activos de Wails con SHA-256. |
| `set-version.ps1 -Version X.Y.Z` | Sincroniza `internal/core/version.go`, `build/config.yml` y el instalador Wails. |
| `verify-release-assets.ps1 -Version X.Y.Z` | Verifica ambos conjuntos de activos de release antes de publicarlos. |

La versión actual es **1.2.0**. La publicación de un nuevo número de versión requiere la acción explícita indicada en la [guía de desarrollo](../docs/development.md#publicar-una-nueva-versión-estable). Los scripts locales no publican una release. El flujo oficial se ejecuta en GitHub Actions y utiliza la compilación estándar sin MemoryProbe.

Los generadores `go run ./cmd/appicon` y `go run ./cmd/lucidegen` actualizan los recursos gráficos cuando se necesita. Consulta [iconografía](../docs/native/iconografia.md) para los argumentos precisos y la procedencia.
