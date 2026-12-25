# Gio: reducción de RAM de carátulas y fuentes (2026-12-25)

> Registro histórico de un candidato o comparación específica. Para el estado actual de 1.2.0 consulta el [resumen de rendimiento](README.md) y la [verificación del release](../releases/verification-1.2.0.md).

## Diagnóstico

Base: `59b714e`. Windows x64, Ryzen 5 5500U, Radeon Vega 7, 16 GiB. Se usó una copia de una biblioteca sintética de 240 WAV silenciosos y 60 imágenes; el perfil de usuario no participó.

El perfil de Go después de navegar y ejecutar una captura explícita (solo diagnóstico) mostró 24 MiB de heap vivo: 6,5 MiB de operaciones de trazado de Gio, 6,5 MiB acumulados en la carga de las 12 fuentes, y aproximadamente 2,9 MiB de imágenes de caché (bytes de píxeles). En el perfil acumulado de asignaciones, `image.NewRGBA` representó 117,6 MiB de 246 MiB; las decodificaciones PNG y los temporales del redimensionamiento explicaron buena parte. Por tanto, no convenía quitar resolución a las miniaturas ni vaciar compulsivamente las cachés.

## Cambios

- Carga solamente los tres archivos tipográficos Go que usa la interfaz: regular, bold y medium. Se conservan sus métricas y pesos originales; las otras nueve variantes no se analizan.
- Las solicitudes de carátulas pendientes se agrupan por identificador, hasta 32 por lote. Un único trabajador decodifica una imagen original y genera las resoluciones solicitadas conservando el mismo redimensionamiento bilineal y el mismo cálculo de color. No se mantienen originales de alta resolución en caché adicional ni se modifican imágenes originales.
- La interfaz sigue sin esperar a la decodificación. Se mantienen los límites de la caché de miniaturas y las resoluciones de 96, 256, 320 y 640 píxeles.
- El perfilado de memoria se compila opcionalmente con `scripts/build-native.ps1 -MemoryProbe` (etiquetas `gio,gio_memprobe`). Con `MN_GIO_PROBE=1`, el comando `memory` devuelve métricas al final de un fotograma y `heap` permite una captura explícita en `MN_GIO_HEAP_DIR`. El binario de producción no compila el perfilador. No se fuerza el recolector ni se manipula el conjunto de trabajo en producción.

## Resultados

Mismas dimensiones de ventana, biblioteca, secuencia de navegación y espera. Memoria privada de Windows en MiB: compromiso privado del proceso; no es exactamente la RAM física residente (conjunto de trabajo). Las cifras son una ejecución pareada, no una garantía para cualquier biblioteca.

### Carátulas de 768×768

| Estado | Antes | Después | Reducción |
|---|---:|---:|---:|
| Inicio | 157,9 | 150,8 | 4,5% |
| Canciones | 158,7 | 151,9 | 4,3% |
| Desplazamiento | 158,3 | 152,2 | 3,9% |
| Regreso al inicio | 164,3 | 156,2 | 5,0% |

### Prueba de estrés con carátulas de 3000×3000

Se generó un JPEG geométrico de 3000×3000, se sustituyeron los BLOB de las 60 imágenes **solo en una copia de la base sintética**, y se recorrieron las 240 pistas. Sin capturas de heap forzadas ni GC manual durante esta prueba. Muestreo de Windows cada 100 ms nominales: 276 y 281 muestras respectivamente.

| Métrica | Antes | Después | Reducción |
|---|---:|---:|---:|
| Privada al entrar en inicio | 230,0 | 214,7 | 6,6% |
| Privada tras desplazamiento | 313,5 | 217,4 | 30,6% |
| Privada al regresar al inicio | 314,9 | 215,7 | 31,5% |
| Pico privado muestreado | 325,6 | 251,7 | 22,7% |
| Pico de conjunto de trabajo | 288,4 | 195,9 | 32,1% |
| Conjunto de trabajo al regresar al inicio | 278,6 | 160,1 | 42,5% |
| CPU acumulada del proceso al final (segundos) | 29,0 | 21,8 | 24,8% |

La caché final mostró 62 entradas y 2.883.584 bytes de píxeles en ambos binarios. Todas las solicitudes habían terminado. Las mejoras reducen el pico y la memoria retenida después del recorrido; no se atribuye a Gio toda la memoria de Windows ni se confunde el heap de Go con el compromiso privado del proceso. La batería no se midió directamente.

No se publicó una versión ni se cambió el perfil instalado anterior.

## Verificación del candidato

- Pruebas con y sin etiqueta Gio y `go vet` de ambos modos aprobadas.
- Pruebas de tipos de fuente y de decodificación agrupada: fallaron antes del cambio y pasaron después.
- 116 capturas sintéticas de 1600×900 y 900×560: 107 idénticas byte por byte; las nueve restantes presentan diferencias de menos del 0,015% de píxeles (máximo 72 píxeles).
- 30 rutas de interfaz ejecutadas en el binario de producción sin errores; máximo observado hasta primer estado listo: 29,77 ms.
- Prueba SMTC con audio sintético: reproducción, pausa, pista siguiente/anterior, portada y cierre de sesión correctos.
- Binario previo: 20.089.856 bytes; nuevo: 18.602.496 bytes. SHA-256 del candidato de producción: CB602D1190B7EC7424A80C61CC46AF2B3013347F63FC0D22C66D0DD5BD11CD4C.
