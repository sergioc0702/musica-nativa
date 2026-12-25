# Scripts de Windows

Ejecutar desde la raíz del repositorio. `bin/` es local y no se versiona.

| Función | Gio | Wails (compatibilidad) |
| --- | --- | --- |
| Compilar | `build-native.ps1` | `wails3 task build` |
| Empaquetar | `package-native.ps1` | `package.ps1` |
| Instalar/desinstalar | `install-native.ps1`, `uninstall-native.ps1` | `install.ps1`, `uninstall.ps1` |
| Preparar release local | `prepare-native-release.ps1` | `prepare-release.ps1` |
| Verificación | `test-native-install.ps1` (perfil aislado) | pruebas Go y frontend |

`set-version.ps1` mantiene sincronizada la versión en `internal/core/version.go`, `build/config.yml` y el instalador Wails. `verify-release-assets.ps1` verifica ambos conjuntos de activos. Preparar archivos locales no publica una release. Para un binario de diagnóstico de memoria, usar `build-native.ps1 -MemoryProbe`; nunca se publica ese binario.
