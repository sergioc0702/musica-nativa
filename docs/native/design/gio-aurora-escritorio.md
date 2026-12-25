# Aurora escritorio — Gio

La identidad y los tokens descritos se mantienen en 1.2.0. Las pruebas de esta ficha corresponden al candidato original del 25-dic-2026, base local 1f9f9d8. Consulta el [diseño actual](README.md) y la [verificación publicada](../../releases/verification-1.2.0.md). El diseño toma los tonos del dock y superficies Aurora del escritorio, no una interpretación aleatoria del nombre.

| Token | RGB |
|---|---|
| Fondo | #151728 |
| Superficie | #29233c |
| Texto | #f6efff |
| Texto secundario | #d0cde8 |
| Acento activo | #f4bfea |
| Contorno base | #8f80c9 |

Degradados opacos de tres paradas a partir de la configuración Aurora del sistema: paneles #2d2244 → #1b2439 → #342844; reproductor/dock #302246 → #172035 → #342340; tarjeta de portada #3e335a → #27314a → #41304f. El fondo central usa una variante más oscura para que tablas y letras conserven contraste. La parada intermedia está al 48%. El compositor dibuja dos segmentos lineales nativos dentro del recorte redondeado; no hay desenfoque, transparencias de escritorio, animaciones ni texturas añadidas.

- Nueva opción incluida **Aurora escritorio**, identificador estable aurora-desktop; predeterminado de perfiles nuevos. Al abrir una biblioteca existente, INSERT OR IGNORE mantiene su preferencia y registra el nuevo tema. La paleta anterior conserva ID aurora y colores y ahora se distingue como Aurora verde. Nocturno y Cobalto conservan su aspecto. Las copias del tema Aurora conservan el degradado mientras mantienen su paleta exacta; si editan colores, se usa el estilo configurable estándar.
- Se aplica en el fondo, navegación, panel de reproducción, barra inferior, flotantes y tarjetas protagonistas, y la galería muestra una miniatura del nuevo estilo. Las acciones se heredan del sistema de diseño ya aplicado a las 27 interfaces.
- Pruebas de contraste de texto, acento y secundario en las doce paradas de color; verificación de geometría del degradado, migración de tema y selección de otros temas sin alterar su apariencia.
- Producción sin nuevos paquetes ni cambios de audio/esquema SQLite. No se cambia la configuración de Windows ni se modifica el perfil personal.

## Validación
go test -tags gio ./..., go vet -tags gio ./... y build-native.ps1 correctos; 90 renders sintéticos de Gio a 1600×900 y 900×560. Prueba real en perfil aislado: navegación de 15 vistas, reproducción, activar Aurora escritorio, volver a Aurora verde y Nocturno, restaurar Aurora escritorio y abrir paneles flotantes. Perfil fuente intacto. La comprobación opcional de la edición Wails sin tag no pudo compilarse porque falta frontend/dist en este checkout; no se modificó el frontend de compatibilidad.

## Rendimiento
Dos pares alternados bloque 4 Nocturno (fallback en la copia sintética con preferencia Aurora desconocida por la base) y Aurora escritorio. 240 WAV silenciosos, 4 s Inicio/Lista, 12 s reproducción, 24 desplazamientos. RAM privada residente y comprometida son medidas distintas; CPU respecto a un núcleo lógico.

| Fase | RAM privada residente base → Aurora (MiB) | Comprometida base → Aurora (MiB) | CPU base → Aurora (% núcleo) |
|---|---:|---:|---:|
| Inicio | 80,32 → 68,29 | 155,22 → 150,65 | 3,64 → 2,31 |
| Lista | 81,40 → 66,43 | 156,87 → 149,42 | 3,51 → 3,32 |
| Reproducción | 84,19 → 70,99 | 158,22 → 152,28 | 11,75 → 9,22 |
| Desplazamiento | 79,89 → 75,73 | 158,04 → 156,14 | 27,71 → 27,95 |

El primer proceso base tenía una residencia más alta (96,60 MiB reproduciendo; el segundo 71,79 MiB). Aurora osciló entre 69,39 y 72,60 MiB. El dato no demuestra una reducción universal atribuible al tema: la residencia fluctúa por proceso; la memoria comprometida y el CPU de reproducción no registraron aumento medio. El desplazamiento CPU subió 0,24 puntos de un núcleo; la GPU no se midió.

SHA-256 base: 748F27ADCCCBCBCAA84C89677B37E38AF4E40E7FECEB1AB562A9317D45121C0E
SHA-256 Aurora: 668F766556F0C0409C195D95FC2D39062CDA2763D95F219F89A0FA47ECC0618F

## Marco de ventana nativo (2026-12-25)

La barra de título Win32 conserva los botones, el menú de sistema, el arrastre, el ajuste y el redimensionamiento de Gio/Windows. Se aplica mediante DwmSetWindowAttribute al HWND real al recibir ViewEvent y al cambiar de tema: fondo Surface y texto Text (contraste mínimo 4,5:1, con respaldo blanco/negro). Windows 11 admite los colores de título y texto; versiones anteriores conservan el marco del sistema si no admiten los atributos. Ninguna modificación global de Windows, ni barra personalizada, ni trabajo adicional por fotograma.

Pruebas de paletas, contraste, orden COLORREF y caché pasadas; suite Gio, go vet y compilación Windows x64 correctos. En el proceso real de prueba, dentro de un perfil aislado, el píxel central del título coincidió exactamente con Aurora verde (#1b201d), Nocturno (#1d1d21) y Aurora escritorio (#29233c). Se confirmó el modo oscuro DWM y se capturó el título real con texto y botones visibles. La prueba funcional de navegación, reproducción, temas y paneles flotantes pasó; la base de datos del fixture no se modificó.

SHA256 del binario verificado: 8EC0555B3F3ABFB1B2297E46BC80A6B89029F659342F09C2B8F2FEDB4ABBB830.

Referencia: https://learn.microsoft.com/en-us/windows/win32/api/dwmapi/ne-dwmapi-dwmwindowattribute