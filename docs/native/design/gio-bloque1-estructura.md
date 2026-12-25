# Música Nativa Gio — bloque visual 1: estructura general

Fecha: 25-dic-2026. Base: 34d4fd2, candidato anterior del rediseño. No se instala ni publica.

## Diseño y arquitectura
- Menú lateral redondeado, marca en dos líneas, biblioteca/colección, selección de páginas padre, estado compacto responsive y Ajustes separado.
- Barra superior: búsqueda, indicador Ctrl+K, botón para limpiar el filtro, añadir música y alternar Reproduciendo.
- Player: superficie independiente, metadatos y favorito, cápsula con cinco controles, progreso, tiempo, accesos a letras/cola/EQ y porcentaje/volumen. En espera limpia posición y duración visuales.
- Panel derecho: estado de reproducción, portada dimensionada a la ventana, metadatos y acciones, cola siguiente que sigue mostrando al menos una pista a 900x560 si existe, accesos de letras y cola.
- `native_chrome_layout.go` contiene geometría pura; `native_sidebar.go`, `native_header.go`, `native_now_playing.go` y `native_player_view.go` contienen responsabilidades visuales. `native_view.go` coordina componentes y conserva contenido de páginas. Estado de reproducción leído una vez, lógica de acciones reutilizada. No se agregaron dependencias, WebView, persistencia ni animaciones continuas.
- Se simplificaron las superficies estáticas de cuatro grupos a una sola forma redondeada, sin bordes dobles; la primera serie había mostrado más CPU. Conserva paleta de los temas y caché de portadas.

## Verificación
- go test -tags gio ./...; go vet -tags gio ./...; build-native.ps1: correctos.
- Pruebas específicas: geometrías 900x560, 1130x560, 1600x900, 2560x1440 (panel mostrado/oculto y menú compacto), búsqueda con evento de puntero y limpieza de filtro, ruta padre activa, separación de controles, cola visible y timeline sin pista.
- 46 renders PNG de la interfaz Gio/D3D11 con datos sintéticos a 1600x900 y 900x560; Nocturno, Aurora, compacto, búsqueda, pausa y en espera. Se revisaron las vistas representativas. No son capturas de una sesión con la biblioteca personal.
- Probe del ejecutable Windows: 14 páginas, reproducción de fixture silencioso, EQ, letras, regreso a Inicio, paneles flotantes, barra lateral/derecha. SHA del perfil fuente sin cambios.

## Rendimiento

Comparación respecto al candidato anterior, no a Wails. Dos pares base/nuevo/nuevo/base, perfil aislado de 240 WAV cortos silenciosos y portadas de prueba. Medianas; CPU es porcentaje de un núcleo lógico, no del equipo entero.

| Fase | RAM privada residente base → bloque 1 (MiB) | Memoria comprometida base → bloque 1 (MiB) | CPU base → bloque 1 (% núcleo) |
|---|---:|---:|---:|
| Inicio | 50,17 → 47,56 | 122,60 → 129,21 | 5,14 → 1,80 |
| Lista | 50,21 → 47,69 | 126,09 → 130,08 | 3,56 → 2,05 |
| Reproduccion | 54,51 → 54,02 | 133,94 → 134,26 | 13,81 → 9,34 |
| Desplazamiento | 59,24 → 60,88 | 148,28 → 141,45 | 38,82 → 26,62 |

La primera versión del bloque mostró CPU de reproducción de 7,83 → 15,71 % de un núcleo. Tras simplificar las superficies, la repetición final muestra 13,81 → 9,34 % y mejora en desplazamiento, con RAM privada de reproducción estable. La RAM residente y CPU de la base varían entre ensayos; no se atribuye toda la mejoría al dibujo ni se promete rendimiento idéntico en cada sesión. La memoria comprometida durante reproducción aumentó ligeramente en la comparación final, y la RAM residente en desplazamiento aumentó aproximadamente 1,65 MiB. No se midieron FPS ni GPU. Conviene una sesión larga con biblioteca real antes de release.

Binario base SHA-256: F49AD2AB8C171F5432B23475A26569B321A0E925A9AF8078183706210972AF61
Binario bloque 1 SHA-256: 7E012DB9087158A29B0C58A317021C6F87AF5F8AE45AF37FA55AD1E4C567EB90
Fixture SHA-256: 5BD9DF6B9B689D394C3CD67D1AD7277B8F3D8658063E6A7FF35A271D0A5D0A76

Artefactos de pruebas locales, no versionados. Perfil real e instalación intactos.