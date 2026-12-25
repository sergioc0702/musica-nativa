# Verificación posterior a la optimización Gio — 25/12/2026

> Registro histórico de un candidato o comparación específica. Para el estado actual de 1.2.0 consulta el [resumen de rendimiento](README.md) y la [verificación del release](../releases/verification-1.2.0.md).

Windows x64, Ryzen 5 5500U, Vega 7, 16 GB; 1580 × 809 px. Misma metodología y huella de biblioteca de la auditoría anterior: 240 pistas sintéticas, 60 portadas, tres listas, letras locales. 150 aperturas del binario + 90 aperturas instrumentadas con portadas de tamaño real + 18 recorridos mediante Clickable. No se cambian archivos ni perfil del usuario. Las pruebas no obligan a instalar o publicar el candidato.

Antes: a6bc16b81356ccb84a8e494024327a4660f439f6823bc09bc14bd59186dc948a; después: cbd22d18ec4fdbf1cb0aeecb4525498a7f929a64888c4c9e6d03a94fc586f867.

## Resumen comparativo

| Métrica | Antes | Después |
|---|---:|---:|
| Primer fotograma, mediana | 7.89 ms | 7.86 ms |
| Primer fotograma, P95 | 13.23 ms | 12.89 ms |
| Primer fotograma, máximo | 29.85 ms | 17.15 ms |
| Arranque, biblioteca lista | 767.94 ms | 854.79 ms |
| RAM residente total, mediana | 122.55 MiB | 180.64 MiB |
| RAM residente total, pico | 139.72 MiB | 192.98 MiB |
| Memoria privada comprometida, mediana | 211.41 MiB | 219.15 MiB |
| Memoria privada comprometida, pico | 228.76 MiB | 231.75 MiB |
| CPU total del equipo, promedio del proceso | 1.43 % | 1.31 % |

Los tiempos de la primera visita a cada vista no son un arranque independiente por vista; los pasos anteriores pueden precargar portadas. La captura de CPU y RAM representa una sesión corta; no es un test de fuga de horas. El P95 y máximo incluyen variabilidad del equipo. El tiempo de entrega no equivale a latencia de fotodiodo del monitor.

## Recorridos con clic

| Recorrido | Pausado antes | Pausado después | Reproduciendo antes | Reproduciendo después |
|---|---:|---:|---:|---:|
| Menú lateral a Ajustes | 11.7 ms | 11.2 ms | 7.2 ms | 6.8 ms |
| Ajustes a Actualizaciones | >1200 ms | 7.9 ms | 135.8 ms | 9.0 ms |
| Ajustes a Carpetas | >1200 ms | 8.3 ms | 112.2 ms | 7.5 ms |
| Ajustes a Temas | >1200 ms | 12.8 ms | 125.2 ms | 13.4 ms |
| Temas a Crear tema | >1200 ms | 10.0 ms | 117.9 ms | 9.3 ms |
| Temas a Ajustes | >1200 ms | 6.3 ms | 108.8 ms | 8.3 ms |
| Diagnóstico a Ajustes | >1200 ms | 5.9 ms | 118.4 ms | 7.7 ms |
| Menú lateral a Álbumes | 10.9 ms | 12.7 ms | 11.8 ms | 10.4 ms |
| Menú lateral a Inicio | 10.5 ms | 11.2 ms | 18.6 ms | 10.9 ms |

Reposo en Álbumes sin reproducción durante 12.4 s: 0 fotogramas no solicitados por sondeo, 437.5 ms CPU, 0 portadas faltantes y 0 pendientes.

## Comparativa por vista

| Vista | Mediana primer cuadro antes (ms) | Mediana después (ms) | Primera visita completa antes (ms) | Después (ms) | Reapertura completa antes (ms) | Después (ms) |
|---|---:|---:|---:|---:|---:|---:|
| Inicio | 11.4 | 11.0 | 331.7 | 112.5 | 10.0 | 10.0 |
| Canciones | 8.9 | 8.5 | 9.4 | 8.9 | 9.0 | 8.6 |
| Álbumes | 10.1 | 9.8 | 576.2 | 319.9 | 10.1 | 10.4 |
| Detalle álbum | 7.0 | 5.9 | 50.3 | 49.8 | 6.8 | 6.9 |
| Artistas | 10.4 | 10.1 | 191.1 | 111.8 | 10.2 | 9.9 |
| Detalle artista | 8.9 | 8.6 | 95.4 | 51.4 | 7.5 | 7.5 |
| Favoritos | 9.1 | 8.7 | 95.7 | 53.5 | 7.9 | 8.2 |
| Playlists | 5.9 | 5.7 | 49.5 | 50.2 | 5.1 | 6.2 |
| Detalle playlist | 3.5 | 3.4 | 11.9 | 14.0 | 11.6 | 14.0 |
| Buscar canciones | 6.0 | 5.5 | 7.1 | 5.9 | 5.3 | 7.5 |
| Cola | 6.5 | 7.0 | 7.7 | 6.2 | 6.9 | 5.9 |
| Ecualizador | 7.0 | 7.5 | 6.9 | 6.7 | 7.0 | 6.5 |
| Letras completas | 3.0 | 3.7 | 10.0 | 8.6 | 7.4 | 7.5 |
| Editor de sincronización | 10.9 | 10.7 | 13.9 | 16.0 | 10.0 | 10.5 |
| Editor por palabra | 6.5 | 7.1 | 7.6 | 7.1 | 6.4 | 6.7 |
| Preferencias de letras | 3.0 | 2.9 | 4.6 | 4.0 | 6.8 | 3.7 |
| Ajustes | 6.6 | 6.5 | 9.3 | 8.1 | 7.7 | 7.6 |
| Temas | 10.2 | 10.9 | 10.8 | 11.1 | 10.2 | 10.1 |
| Crear tema | 6.8 | 7.8 | 9.6 | 8.4 | 8.0 | 7.7 |
| Editar/duplicar tema | 7.5 | 7.4 | 8.0 | 7.5 | 6.9 | 7.9 |
| Carpetas | 3.5 | 3.9 | 5.3 | 6.7 | 3.6 | 3.9 |
| Diagnóstico | 4.3 | 4.9 | 6.0 | 8.4 | 4.4 | 4.1 |
| Atajos | 7.8 | 7.5 | 8.4 | 13.4 | 7.1 | 7.4 |
| Actualizaciones (local) | 4.6 | 4.3 | 7.1 | 6.1 | 5.1 | 4.4 |
| Letras flotantes | 8.1 | 7.8 | 18.0 | 16.1 | 21.4 | 15.6 |
| Cola flotante | 10.6 | 9.6 | 10.5 | 10.6 | 12.5 | 9.4 |
| Ecualizador flotante | 9.4 | 10.0 | 10.4 | 9.1 | 9.8 | 9.8 |
| Tres paneles flotantes | 13.1 | 12.7 | 13.9 | 12.9 | 11.9 | 34.6 |
| Menú compacto | 8.1 | 8.0 | 8.5 | 52.5 | 8.0 | 6.3 |
| Panel reproducción lateral | 8.5 | 8.0 | 9.6 | 8.9 | 8.9 | 8.3 |

## Cambios y límites

- Una invalidación adicional al consumir un clic real dentro del dibujo, sin temporizador continuo. Prueba de regresión: un clic pide un cuadro, los cuadros ociosos no.
- Dos trabajadores acotados para cargar y redimensionar imágenes fuera de la interfaz; mismo algoritmo de escalado y mismas imágenes. Caché de 32 miniaturas de 256 px (máximo teórico 8 MiB de píxeles crudos), frente a 16 entradas anteriores que no podían conservar 24 elementos de una cuadrícula. No se agregan archivos de caché en disco ni copias de las portadas originales.
- Variantes de los iconos vectoriales por tamaño físico y color, límite de 256, sin cambiar los símbolos ni el tema. Los iconos mayores de 96 px no se retienen.
- Pruebas nuevas de límite y duplicados de miniaturas, variantes de iconos, y repintado único. go test -tags gio ./..., go vet -tags gio ./... y compilación Windows correctos.

La aplicación instalada y la versión publicada permanecen sin cambios. Candidato preparado en la rama local.

## Control de memoria: repetición del binario original en la misma sesión

La memoria residente del primer ensayo anterior fue considerablemente menor. Para controlar la variación de residencia del sistema, volvimos a ejecutar exactamente el binario original después del candidato (otras 150 aperturas con la misma biblioteca y tamaño de ventana).

| Métrica | Original repetido | Optimizado |
|---|---:|---:|
| Primer cuadro mediana | 7.40 ms | 7.86 ms |
| Primer cuadro P95 | 13.08 ms | 12.89 ms |
| Primer cuadro máximo | 31.71 ms | 17.15 ms |
| Arranque | 891.45 ms | 854.79 ms |
| RAM residente total mediana | 213.19 MiB | 180.64 MiB |
| RAM residente total pico | 227.04 MiB | 192.98 MiB |
| Privada comprometida mediana | 235.78 MiB | 219.15 MiB |
| Privada comprometida pico | 249.74 MiB | 231.75 MiB |
| CPU proceso / capacidad lógica total | 1.31 % | 1.31 % |

La ejecución original repetida tuvo mayor memoria residente que la original inicial; Windows puede mantener diferentes páginas residentes entre pruebas. La privada comprometida es una comparación adicional útil: la mejora de latencia no implica una disminución garantizada de la memoria comprometida. No se afirma haber resuelto una fuga ni una mejora de arranque.
