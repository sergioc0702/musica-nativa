# Vaporwave — Horizonte 1989 (Gio)

Familia de diseño separada de las seis paletas de Mi Música Android: Atardecer rosa, Menta y lila, Noche púrpura, Durazno, Océano y Cromo. Cada paleta mantiene por separado el cielo, el sol, la cuadrícula, el horizonte y sus colores editables; el selector recuerda la última variante de esta familia.

## Identidad y distribución

- Space Grotesk Medium y Bold de ancho normal (instancias estáticas generadas a partir del archivo variable de Android con FontTools durante el desarrollo, sin dependencia en ejecución). VT323 se reserva a indicadores VHS y etiquetas breves.
- Iconos vectoriales propios para navegación, reproducción, cola, volumen y ecualizador; los significados y acciones compartidos no cambian.
- Encabezado horizontal y navegación centrada adaptativa. En anchuras pequeñas se simplifican etiquetas sin perder acciones.
- Inicio y Escena con sol de franjas, cordillera, palmeras curvas, cuadrícula en perspectiva y reloj VHS. Colores del texto sobre el paisaje mantienen un tratamiento legible en todas las paletas.
- Galería de álbumes sin tarjetas pesadas, portada cuadrada con relación de aspecto original preservada, título en dos líneas y artista alineado; se revela el botón de reproducción al interactuar. La vista normal conserva los enlaces al grupo y las acciones de la biblioteca. El panel derecho es informativo.
- La Escena no duplica el transporte, el reproductor inferior sigue siendo la única barra permanente.

## Recursos

`internal/frontend/themes/vaporwave/identity.go`, [palette/vaporwave.go](../../internal/frontend/palette/vaporwave.go) y [scenes/vaporwave.go](../../internal/frontend/scenes/vaporwave.go) contienen la identidad, la paleta de superficies y el renderizado. El catálogo vive en `internal/domain/themes/vaporwave/palettes.go`. Se reutilizan el audio, los componentes de biblioteca y la caché de carátulas existente (miniaturas de 96 px). La animación de la cuadrícula y estrellas es una función de la posición de reproducción; no se añade un temporizador, vídeo, shader personalizado, WebView, ni trabajo en segundo plano. Se detiene en pausa, al minimizar, perder foco, cubrir la escena o activar movimiento reducido. Solo se dibujan un número acotado de puntos, líneas y curvas por frame.

Pruebas: geometría de shell, tarjetas cuadradas, solapa y títulos adaptables; seis paletas, contraste, glifos y pesos reales de fuente, cambio de paleta sin recrear shaper, condición de movimiento; fixture visual 1600×900 y 900×560. Suite Gio y `go vet` aprobados.
### Optimización adicional del paisaje

El primer render del diseño redibuja la geometría del paisaje completo. Para reducir el costo residual, el fondo fijo se genera de forma nativa con rasterización vectorial de Go y una sola imagen de caché acotada (1024×384, 1,5 MiB RGBA como máximo). No se importa una imagen externa, no se precalculan cuadros de animación y no se recrea la textura por frame. Cambiar paleta o modalidad reemplaza la única entrada; al salir de la familia se libera. Cuadrícula móvil y estrellas cambian con la posición de reproducción, usando el ritmo preexistente. Un test verifica reutilización exacta de ImageOp, fase congelada y reemplazo al cambiar de paleta.

## Mediciones verificadas

Windows, Ryzen 5 5500U/12 hilos, Vega 7/16 GB; perfiles temporales independientes clonados de la misma biblioteca sintética (12 WAV silenciosos), dos muestras de 8 s por escenario en la versión final. Se comparó también Mixtape con idéntica biblioteca. En ambas rondas del candidato final se comprobó foco al iniciar la medición; la fase animada se verificó separadamente en la prueba del fondo.

| Escenario | CPU un hilo lógico | CPU total aproximada | Memoria privada comprometida | Cuadros/s |
|---|---:|---:|---:|---:|
| Inicio reproduciendo | 9,83–12,29 % | 0,82–1,02 % | 117–125 MiB | 4,30–4,44 |
| Escena reproduciendo | 4,62–9,62 % | 0,39–0,80 % | 123–128 MiB | 4,31 |
| Escena minimizada | 4,04–5,38 % | 0,34–0,45 % | 122–128 MiB | 0,74 (incluye restauración/sonda) |
| Escena en pausa | 0–0,39 % | 0–0,03 % | 119–125 MiB | 0,12 (sonda) |

La primera versión vectorial sin caché registró 121–140 MiB comprometidos y hasta 12,11 % de un núcleo, sin foco confirmado; Mixtape registró 112–120 MiB comprometidos y 3,27–4,81 % de un núcleo en reproducción visible sin foco confirmado. Los escenarios y el estado de foco no permiten atribuir una reducción uniforme de CPU; la caché limita el trabajo de fondo y se confirma que no aumentó la cadencia de repintado. No se midió autonomía de batería. El perfil real conserva 177 canciones, 77 portadas, 166 letras y 205 reproducciones (SQLite quick_check correcto, antes y después de la actualización). Copia de seguridad previa creada.

Perfil real, una vez estabilizada la carga de Inicio y en pausa: 105,4 MiB residentes privados, 138,64 MiB de conjunto de trabajo total y 184,02 MiB de memoria privada comprometida; 0 % de CPU durante 10 s. Estas cifras no son equivalentes entre sí. Se dejó abierta esta versión local con Atardecer rosa sin publicar ni reemplazar el instalador oficial.
