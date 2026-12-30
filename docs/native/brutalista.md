# Brutalista — implementación nativa Gio

Diseño aprobado: prototipo HTML Brutalista V2 (25/12/2026). Se traslada a Go + Gio, no se incrusta HTML, y se preserva Estándar/Aurora.

## Contrato visual y funcional
- Diseño independiente de la paleta, seis paletas incluidas y protegidas; copiar permite variar colores sin perder la identidad.
- Geometría rectangular compartida entre navegación, tablas, portadas, botones, ajustes, diálogos y reproductor. Superficie hero de color sólido, etiqueta industrial, portada real, acción Escena.
- Inicio conserva historial, recientes, artistas, redescubre, mezclas y colección; en ancho suficiente recientes y ranking comparten fila. El panel lateral no duplica transporte.
- Escena: portada real, número de cola, canción/artista/álbum, tiempo y señal visual decorativa, no audio-reactiva; controles en reproductor persistente.
- Movimiento habilitable, <=30 actualizaciones decorativas/s, únicamente Inicio/Escena visibles con una pista sonando, sin temporizador/goroutine propia. Pausa, minimización, ocultamiento y otros temas no solicitan cuadros adicionales. No WebView, filtros, nuevas imágenes masivas ni cambios de motor.
- Trabajar en rama feat/gio-brutalista, sin publicar ni modificar datos de usuario para pruebas. Las métricas serán comparadas con 1.2.0; no garantizar equivalencia.

## Pasos
1. Falla/paso: seis paletas con Design brutalista, prueba de persistencia de copia y preferencia de movimiento. Añadir columna design de forma aditiva, preservar versión anterior, sembrar paletas solo Gio y exponer preferencia.
2. Falla/paso: pruebas de geometría responsiva de hero/escena, política de fotogramas y estilo. Implementar estilo nativo compartido, hero y escena, controles existentes.
3. Falla/paso: probar selector, transición a Estándar, rectángulos de seek, imágenes headless en 1600x900 y 900x560. Integrar galería y ajustes, política de Windows visible y sin animación.
4. Ejecutar Go test/vet (Gio y legado), compilación, smoke de aplicación en perfil aislado, verificar visuales y rendimiento. Informar límites.


## Verificación local (candidata de desarrollo, 25/12/2026)

12 WAV silenciosos sintéticos de 90 s, 12 portadas de 640 px; misma instancia Gio, perfiles aislados, pulsos de 5 s y ventana activada. CPU como porcentaje de un núcleo lógico, memoria residente (working set) y memoria privada comprometida; no es una medición de energía ni una comparación universal. Los cuadros incluyen audio, consultas de prueba y UI; la cadencia decorativa programada es 66 ms en Inicio y 42 ms en Escena.

| Escenario | CPU 1 núcleo | RAM residente (MiB) | Privada (MiB) | Cuadros/s totales |
|---|---:|---:|---:|---:|
| Aurora, Inicio reproduciendo | 5.52% | 87.1 | 118.96 | 4.32 |
| Brutalista, Inicio reproduciendo | 8.63% | 88.98 | 120.79 | 16.17 |
| Brutalista, Escena reproduciendo | 10.79% | 79.39 | 111.06 | 24.07 |
| Brutalista, Escena sin animación | 4.92% | 79.44 | 110.98 | 4.53 |
| Brutalista, Escena en pausa | 0.92% | 79.49 | 111.06 | 0.20 |
| Aurora, Inicio en pausa | 0.31% | 79.81 | 111.25 | 0.20 |

Los 0.20 cuadros/s en pausa incluyen la consulta final de medición; se verificó que la escena no programa otra invalidación estando pausada, con animaciones deshabilitadas, fuera de la vista o con la ventana inactiva. No se midió batería. Muestras de proceso: [CSV](../performance/brutalista-synthetic.csv). La medición corresponde a la compilación del 25/12 previa al retoque de altura del título y no a un release publicado. Capturas de prueba en resoluciones 1600×900 y 900×560, todas las paletas; datos sintéticos, no biblioteca personal.

**Verificación de la candidata final:** compilación, pruebas y vet Gio y legado correctos; 34 capturas específicas de Brutalista, incluida escena, paletas, vistas de biblioteca y ajustes. Se probó apertura del perfil existente previa copia de seguridad consistente: el esquema migró sin pérdida de pistas, letras, escuchas ni playlists. Se restauró la opción de elegir Estándar en la galería. No se publicó un release y el binario oficial 1.2.0 no se sobrescribió.

## Selector separado

En Ajustes, **Tema** selecciona la familia de diseño y **Paleta de colores** filtra sus paletas. La última paleta elegida por familia se guarda de forma atómica con la selección activa; no se mezclan las paletas de Estándar y Brutalista. Al borrar una paleta personalizada activa se conserva el diseño, escogiendo su paleta incluida predeterminada. La copia o creación personalizada hereda el diseño actual.

## Identidad visual por diseño

Estándar conserva Go y los iconos Lucide. Brutalista reutiliza las fuentes Anton (titulares) y Archivo SemiBold/ExtraBold (interfaz) del repositorio Android, con 48 roles de iconos Material sólidos. Las fuentes SIL OFL y los iconos Apache 2.0 incluyen sus licencias en `internal/frontend/themes/brutalista/fonts/` y mediante `--icon-license`. El catálogo de identidades se resuelve por Design, no por ID de paleta; los iconos reutilizan la caché acotada y las fuentes se analizan al entrar en el tema. Solo el cambio de familia reconstruye el shaper.

Inicio y Escena calculan el ajuste de títulos con las métricas de glifos reales y un máximo de dos líneas; la misma utilidad se usa en Inicio Estándar. Se reduce el tamaño y se recorta con elipsis si sigue sin caber, sin recortar verticalmente la segunda línea ni superponer el artista. La medición queda acotada a dos resultados por UI, se recalcula al cambiar texto, tamaño, DPI o identidad.

### Protocolo para las siguientes familias

Cada familia incorporada debe declarar fuentes para cuerpo, énfasis y titulares, un conjunto de iconos por rol semántico y su política geométrica propia; todas sus paletas comparten dichos recursos. Mantener la identidad de Mi Música Android: Kawaii (Fredoka, iconos redondeados), Terminal (JetBrains Mono, símbolos de consola), Mixtape (Reenie Beanie/Barlow Condensed, iconografía de casete), Vaporwave (Space Grotesk/VT323, formas retro) y Cyberpunk (Chakra Petch, iconografía angular). Propuestas pendientes, no diseños implementados. Cada incorporación debe probar nombres largos, caracteres acentuados, dimensiones y DPI distintos, así como el estado favorito y los controles de transporte; no reutilizar indiscriminadamente los pesos o los iconos de Brutalista.
