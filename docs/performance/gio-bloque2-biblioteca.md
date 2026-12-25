# Música Nativa Gio — bloque visual 2: biblioteca

25-dic-2026. Base: 057b23d (bloque 1). Rama local feat/gio-ui-redesign. Instalación y GitHub intactos.

## Nueve vistas
- Inicio editorial: portada protagonista con degradado de tema/portada, estadísticas reales del catálogo, tres accesos a mezclas, estantes con reproducción directa, recientes, populares, artistas y redescubrimiento.
- Canciones y Favoritos: tabla virtualizada adaptativa, metadata en dos líneas cuando hay poco ancho, duración, estado activo y acción de favorito independiente. Los corazones se pintan al estar marcados, seleccionados, reproduciendo, enfocados o bajo cursor para reducir ruido y trabajo de dibujo.
- Directorios de álbumes y artistas: tarjetas con arte del catálogo; las imágenes circulares de artistas representan una portada de ese artista, no fotografías remotas. Botón de reproducción directa separado de abrir detalle.
- Detalle de álbum, artista y playlist: portada o mosaico, título, metadata, duración, volver, reproducir, aleatorio y ordenamiento. La playlist conserva la acción de quitar selección.
- Playlists: mosaicos de hasta cuatro portadas, formulario de creación, agregar pista y confirmación de borrado.
- Los detalles y cola mantienen orden original salvo orden explícito en álbum/artista/playlist; búsqueda dentro de colecciones mantiene secuencia. Se corrigen estados vacíos de búsqueda y se conserva orden seleccionado durante la recarga.

## Código y pruebas
- native_library_view.go enruta las nueve vistas; native_library_layout.go guarda geometría pura; native_library_cards.go, native_track_table.go, native_playlists_view.go y native_library_sort.go aíslan responsabilidades. Se reutilizan widgets, caché, temas, player y acciones existentes; el shell no conoce detalles de biblioteca. La tabla compartida mantiene acciones de cola, sin rediseñar el resto de ese bloque.
- Totales calculados sólo al filtrar y portada de detalle cacheada al navegar; listas virtualizadas, sin animaciones permanentes ni nuevas dependencias. No se modifica motor, esquema SQLite ni perfil instalado.
- go test -tags gio ./..., go vet -tags gio ./..., build-native.ps1: correctos.
- Pruebas específicas: geometría 450–1400 dp, orden original y explícito, estadística, vacíos de búsqueda, visibilidad condicional, eventos reales del router Gio para reproducción directa sin abrir detalle, favorito sin reproducir y doble confirmación de borrado.
- 52 renders de Gio/D3D11 (1600×900 y 900×560) con datos y portadas sintéticos; revisión de las nueve vistas y variantes compactas, Aurora y estado de añadir a lista.
- Ejecutable Windows con copia aislada de 240 WAV silenciosos y 60 portadas: 14 páginas, reproducción, EQ, letras, paneles, detalle álbum/artista, búsqueda, marcado y restauración de favorito, creación de playlist, agregar y quitar pista. SHA-256 del perfil fuente intacto.

## Rendimiento
Dos pares alternados base/nuevo/nuevo/base frente al bloque 1. 4 s Inicio/Lista, 12 s reproducción y 24 desplazamientos, mediana de muestras. CPU expresada respecto a un núcleo lógico.

| Fase | RAM privada residente base → bloque 2 (MiB) | Memoria comprometida base → bloque 2 (MiB) | CPU base → bloque 2 (% núcleo) |
|---|---:|---:|---:|
| Inicio | 59,31 → 49,29 | 140,71 → 128,91 | 4,09 → 2,05 |
| Lista | 52,90 → 46,75 | 134,97 → 127,16 | 4,61 → 2,55 |
| Reproduccion | 52,82 → 51,88 | 132,75 → 131,04 | 9,90 → 7,83 |
| Desplazamiento | 59,06 → 58,84 | 138,93 → 136,99 | 28,39 → 31,47 |

En la primera serie, el coste de CPU subió durante desplazamiento (40,03 → 50,91 % de un núcleo) y reproducción (9,12 → 11,34 %). Tras simplificar la visibilidad de indicadores de favorito y repetir en dos pares, se observan 52,82 → 51,88 MiB de RAM privada reproduciendo y 9,90 → 7,83 % CPU. Desplazamiento: RAM privada prácticamente igual y CPU mediana 28,39 → 31,47 % de un núcleo (3,08 puntos; variabilidad entre corridas). No se atribuye toda la diferencia al render de iconos: son ensayos breves con WAV cortos y carga del sistema variable. No se midieron GPU ni FPS ni se prueba una biblioteca real prolongada; no acredita paridad universal.

SHA-256 base: 7E012DB9087158A29B0C58A317021C6F87AF5F8AE45AF37FA55AD1E4C567EB90
SHA-256 bloque 2: 6FC0B09F189E3513309124F0FA7A9DC80A1874FDC561E3DA671090D0B2DA49BA
SHA-256 perfil sintético fuente: 5BD9DF6B9B689D394C3CD67D1AD7277B8F3D8658063E6A7FF35A271D0A5D0A76

Capturas y perfiles no versionados.