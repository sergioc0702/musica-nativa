# Rediseño visual Gio — Etapa 1: sistema visual compartido

Fecha: 25 de diciembre de 2026. Rama local `feat/gio-ui-redesign` sobre `4d06e58` (versión 1.1.0). Esta es la primera de cinco etapas del rediseño de la interfaz Gio; no es una publicación ni una promoción a `master`. La instalación principal y el perfil real no se tocaron.

## Alcance implementado

- `native_design.go`: tokens compartidos de espaciado, radios, alturas de control, iconos y escala tipográfica; helpers de paleta derivada (`surfaceRaised`, `surfaceHover`, `surfaceSunken`, `lineStrong`, `accentBorder`); `onAccent` elige texto claro u oscuro según la luminancia del acento; componentes `framedBox`, `strokeBox`, `card`, `cardRaised`, `divider`, `text`, `pageTitle`, `sectionTitle`, `cardTitle`, `caption`, `emptyState`, `inputField`, tonos de botón (`buttonTone`) y anillo de foco.
- `native_widgets.go`: paleta por defecto alineada con el tema incluido Nocturno; `label`, `box`, `icon`, `button`, `artSize` y `slider` delegan en los helpers. Los botones de acción centran icono y etiqueta con tamaño `typeUI`, truncado con elipsis y relleno adaptativo; `buttonLeading` conserva alineación a la izquierda para la navegación lateral, cabeceras de tabla, filas de listas, ajustes y líneas de sincronización.
- Migración de los consumidores existentes (`native_view.go`, `native_theme.go`, `native_actions.go`, `native_home.go`, `native_groups.go`, `native_extras.go`, `native_lyrics_page.go`, `native_lyrics_editor.go`, `native_lyrics_preferences.go`) a los helpers compartidos; no quedan llamadas a `u.label` fuera de los helpers y sus pruebas.
- Sin dependencias nuevas: Gio 0.10.3, GoFont y los iconos de `materialdesign/icons` ya presentes. No se modificaron el motor de audio, SQLite, SMTC ni el esquema de datos; el estado de interfaz sigue en memoria.
- `native_design_test.go`: pruebas de orden de tokens, contraste WCAG 2.1 en los temas incluidos y en un tema claro personalizado (texto principal ≥ 7:1; secundario, selección y acento ≥ 4.5:1; borde de acento ≥ 3:1), `onAccent` con acentos personalizados claros y oscuros, estados de `buttonTone` y montaje real con shaper GoFont y contextos mínimos sin pánico.

## Compilación y pruebas

- `go test -tags gio ./...`: correcto (`musica-nativa 6.709s`; `cmd/resourcegen` e `internal/library` correctos; `cmd/appicon` sin pruebas).
- `go vet -tags gio ./...`: sin salida, código de salida 0.
- `.\scripts\build-native.ps1`: correcto. `bin/musica-nativa-gio.exe` ocupa 19.500.032 bytes y su SHA-256 es `03F3F5434346E8B90E592D1725C541A9FE0677EB975B0B878B51FE3A1BA89780`. El recurso `*.syso` temporal se elimina al terminar.
- Base de comparación: `bin/base-gio.exe` (árbol limpio `4d06e58`, compilado con las mismas opciones), 19.441.664 bytes, SHA-256 `6BB853443D7DFFB5DC81B45DC6BCD98103471B61610D7449BC63594362699210`.

## Verificación funcional y visual

- Prueba funcional con `MN_GIO_PROBE=1` sobre una copia aislada del perfil sintético de 240 pistas WAV y 60 carátulas PNG: 14 vistas, reproducción, ecualizador, letras y regreso a Inicio correctos; SHA-256 del perfil de origen sin cambios.
- Revisión visual con 63 capturas PNG del `u.draw` real renderizado mediante `gioui.org/gpu/headless` (D3D11) en tres tamaños: 1600×900, 960×660 y 900×560, con 21 estados por tamaño (Inicio, Canciones, selección de fila, Álbumes, grupo, Artistas, Favoritos, Playlists, Letras, sincronización, Cola, Ecualizador, Ajustes, Temas, edición de tema, Carpetas, Diagnóstico, Atajos, ajustes de letras y confirmaciones de Carpetas y Temas).
- Ajustes aplicados tras la revisión visual: etiquetas de botón con `typeUI` centradas y truncables, variante `buttonLeading` para filas y navegación, relleno horizontal reducido en botones estrechos, ancho de acciones de Temas ampliado a 96 px para que «Confirmar» y «Descartar» no se trunquen y filas de sincronización alineadas a la izquierda.
- Limitación de entorno: la captura GDI de la ventana real (`CopyFromScreen`/`PrintWindow`) devuelve blanco en esta máquina también con `base-gio.exe`, por lo que no se usó como evidencia visual. La ventana real se validó con el probe funcional y el render headless usa el mismo código de dibujo `u.draw`; no es una captura del swapchain de hardware.

## Rendimiento comparativo frente a la base Gio

Objetivo de la etapa: introducir el sistema visual sin degradar el bajo consumo de la edición Gio. Se compara `base-gio.exe` (4d06e58) con el ejecutable de esta etapa; no se compara con Wails.

Método: Dos pares alternados base/nuevo/nuevo/base después de limitar radios excesivos al tamaño del rectángulo. Inicio y lista 4 s, reproducción 12 s, 24 desplazamientos. Se reportan medianas entre ejecuciones. CPU expresada como porcentaje de un núcleo lógico (12 disponibles).

| Fase | RAM privada residente base → nueva (MiB) | Memoria comprometida base → nueva (MiB) | CPU base → nueva (% núcleo) |
|---|---:|---:|---:|
| Inicio | 45.55 → 46.16 | 122.05 → 131.40 | 2.80 → 2.59 |
| Lista | 48.09 → 46.68 | 125.12 → 136.86 | 1.28 → 1.29 |
| Reproducción | 52.11 → 50.87 | 132.74 → 140.78 | 10.00 → 10.15 |
| Desplazamiento | 58.00 → 58.63 | 143.23 → 172.01 | 31.92 → 49.15 |

Una primera comparación mostró CPU superior durante reproducción; las repeticiones muestran variabilidad también en la base. El último ensayo muestra reproducción comparable y RAM residente estable, pero mayor CPU y memoria comprometida durante desplazamiento. Queda como objetivo de optimización para las etapas siguientes; no se declara ausencia de regresiones. Los radios de píldora se acotan a la mitad de la dimensión menor con prueba unitaria.

Limitaciones del ensayo: los valores corresponden a este equipo, a la biblioteca sintética indicada y a la presión de memoria del momento; no son una garantía para bibliotecas reales, temas con fondo personalizado u otras configuraciones. La prueba de reproducción usa WAV silenciosos y no evalúa calidad de audio ni FPS reales. La captura GDI de la ventana real no fue utilizable en este entorno, como se indica arriba.

Evidencias locales fuera del repositorio (`%LOCALAPPDATA%\Temp\opencode\mn-stage1\`): `bench-suite\suite-summary.json`, `bench-suite\suite.log`, `bench-suite\runs\*\result.json`, `samples.csv`, `samples.detail.csv` y `probe.log`; `render4\*.png`; `run1.log` de la primera pasada funcional y la bitácora de la repetición final. No se versionan binarios, capturas ni perfiles de prueba.
