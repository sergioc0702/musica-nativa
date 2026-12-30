# Mixtape (Gio)

Mixtape es una familia nativa independiente del selector de colores. Su identidad incorpora Bricolage Grotesque (texto y encabezados legibles), Reenie Beanie (solo logotipo y etiquetas decorativas), iconos de tocacintas y teclas físicas. Las seis paletas provienen de Mi Música Android: Ahumado, Naranja, Cinta azul, Menta, Chicle y Uva. Se conservan los colores del casete de Android; las superficies de algunas paletas de escritorio se ajustan para satisfacer las pruebas de contraste de Gio.

## Arquitectura

- El catálogo vive en `internal/domain/themes/mixtape/palettes.go`; las preferencias existentes recuerdan la última paleta de cada familia y permiten duplicarlas y editarlas.
- [palette/mixtape.go](../../internal/frontend/palette/mixtape.go), `internal/frontend/themes/mixtape/identity.go` y [scenes/mixtape.go](../../internal/frontend/scenes/mixtape.go) separan las superficies, fuentes/iconos y geometría/renderizado. Los controles de audio, cola, buscador, letras, ecualizador y actualizador siguen usando el motor compartido.
- Las carátulas se enmarcan como estuches sin alterar los archivos originales ni aplicar filtros. Se usan las miniaturas y límites de caché existentes (96 y 256 px).
- El casete se dibuja con operaciones vectoriales de Gio. El movimiento se calcula con la posición de reproducción existente, sin temporizador adicional ni renderizado decorativo a 60 FPS. Se detiene al pausar, minimizar, perder foco, cubrir la escena o activar movimiento reducido. No se usa WebView, canvas web, vídeo, ni trabajadores adicionales.
- Las fuentes se incluyen con licencia OFL y se analizan solo al seleccionar la familia; cambiar de paleta no reconstruye el shaper.

## Validación

Pruebas nativas de las seis paletas y contraste, geometría 640–1920 dp, títulos largos y ausencia de solapamiento en el héroe, selección por familia, glifos e inhibición de animación. Fixture visual a 1600×900 y 900×560. `go test -tags gio ./...`, `go vet -tags gio ./...`, `go test ./...` y `go vet ./...`: correctos.

## Rendimiento

Las mediciones se realizan en Windows, Ryzen 5 5500U, 16 GB, Vega 7; perfiles temporales idénticos con 12 WAV silenciosos, sin modificar la biblioteca personal. CPU se expresa como porcentaje de un núcleo lógico (100 % equivale a 1 de los 12); memoria privada comprometida no es idéntica a RAM residente. El conteo de cuadros minimizado incluye la consulta y restauración de la ventana. No se calcula autonomía de batería a partir de CPU.

### Resultado observado

Dos rondas de la primera versión Mixtape con temporizador decorativo y dos rondas de la versión optimizada, más una muestra de control con entrada aislada. En sesión visible, el contador de repintados bajó de 10,6–11,5 a 4,3–4,4 cuadros/s (aprox. 60 % menos). El CPU de la primera versión fue 6,55–10,40 % de un núcleo en Inicio y 4,23–9,45 % en Escena. La versión optimizada registró 4,04–5,78 % y 4,04–4,62 % respectivamente (aprox. 0,34–0,48 % del CPU total de 12 hilos); minimizada 3,47–4,43 %. La muestra aislada en pausa y con foco registró 0 % CPU, 117,90 MiB de memoria privada comprometida y 93,52 MiB residentes totales; otras muestras en pausa oscilaron entre 0,77 y 2,89 % de un núcleo.

Las muestras optimizadas en reproducción tuvieron la ventana visible pero no el foco confirmado; las pruebas de movimiento comprobaron la condición con foco por separado. El conteo de cuadros no requiere temporizador de Mixtape independientemente del foco. Con la misma biblioteca sintética, la memoria privada comprometida de la versión final varió entre 118 y 155 MiB (Ficha: 106–110 MiB; Ficha usa carátulas pixeladas de 64 px). No se afirma que Mixtape reduzca RAM respecto a Ficha. Los datos de proceso varían entre lanzamientos por cachés y estado del sistema.

Biblioteca personal de 177 pistas, tras estabilizar carga y en pausa: 90,32 MiB de conjunto residente total, 57,20 MiB residentes privados, 167,86 MiB privados comprometidos y 0 % CPU durante 10 s. Se verificó SQLite quick_check y las cuentas de 177 canciones, 77 portadas, 166 letras y 205 reproducciones antes y después; copia de seguridad previa realizada. Sin publicación ni cambios al instalador oficial.

### Ajuste de legibilidad

Tras probar Mixtape, se sustituyó Barlow Condensed por Bricolage Grotesque Medium y Bold, de ancho normal. Reenie Beanie queda reservada al logotipo y la etiqueta decorativa del casete. Se aumentaron selectivamente los textos de lectura y botones en los espacios que lo permiten, se ajustaron los títulos del reproductor compacto a dos líneas y se verificaron las vistas nativas a 900×560 y 1600×900. El motor de animación y el límite de carátulas no cambiaron. Las métricas anteriores corresponden a la revisión previa al cambio de fuente.
