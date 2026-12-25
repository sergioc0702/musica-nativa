# Optimización de energía y memoria temporal de Gio — 25-12-2026

> Registro histórico de un candidato o comparación específica. Para el estado actual de 1.2.0 consulta el [resumen de rendimiento](README.md) y la [verificación del release](../releases/verification-1.2.0.md).

## Cambios

- La decodificación PCM espera notificaciones de consumo, reanudación o cancelación en vez de crear temporizadores de 3/12 ms. Se mantiene el búfer original de dos segundos y el procesamiento de audio existente.
- Cuando no hay reproducción, el chequeo periódico suspende el dispositivo WASAPI con `Stop`, sin destruir su configuración. `Play` y reanudar lo despiertan con `Start`; un seek en pausa no lo despierta. Los cambios de dispositivo, selección y error siguen gestionados por el servicio.
- La interfaz compara el orden de cola con el snapshot previo antes de reconstruirlo; cambios de volumen, ecualizador y otras acciones sin cambios de cola no copian todas las pistas. La pista actual se memoriza por ruta hasta que cambia la biblioteca/cola, y se liberan las agrupaciones que ya no se muestran.

## Prueba de una biblioteca grande

Microbenchmark fijo de 10.000 pistas, simulando un comando de audio sin alterar la cola. AMD Ryzen 5 5500U, Go en Windows; ejecución `go test -tags gio ./internal/gioapp -run '^$' -bench '^BenchmarkNativeUnchangedQueueAfterCommand$' -benchmem`.

| Métrica por comando | Antes | Después |
|---|---:|---:|
| Tiempo | 5.182 ms | 0.0207 ms |
| Bytes asignados | 9.026.859 | 0 |
| Asignaciones | 20 | 0 |

Es un microbenchmark de la ruta de datos, no una medición de la RAM total. No se reduce la calidad de carátulas, audio o renderizado.

## Consumo del proceso

Binarios Windows de producción del mismo proyecto, perfil temporal con 240 WAV silenciosos y una pista sintética de 180 s, mismo equipo y ventana. Una ejecución completa por binario, aproximadamente 12 s inactivo, 15 s reproduciendo, 15 s en pausa y 8 s reanudado. CPU expresada como porcentaje de la capacidad total de los 12 procesadores lógicos.

| Estado | CPU antes | CPU después | Memoria privada comprometida antes | Después |
|---|---:|---:|---:|---:|
| Sin reproducción | 0,196% | 0,042% | 143,5 MiB | 151,2 MiB |
| Reproduciendo | 0,534% | 0,478% | 137,8 MiB | 152,8 MiB |
| Pausado | 0,217% | 0,042% | 137,7 MiB | 152,7 MiB |
| Reanudado | 0,457% | 0,580% | 137,6 MiB | 152,6 MiB |

Ahorro en pausa aproximadamente 81%; en reposo aproximadamente 79%. La pausa conservó exactamente la posición y no emitió cuadros adicionales. La reanudación avanzó la canción con normalidad. Una repetición del original, interrumpida después de la fase inactiva, registró 0,225% CPU en reposo. No se midió consumo eléctrico/batería directamente. La RAM privada y residente total fue mayor en esta única comparación completa: no se atribuye una reducción de RAM total a los cambios; se verificó la eliminación de asignaciones evitables y la liberación de datos no visibles. La comparación corta de reproducción/reanudación no demuestra una mejora sostenida de CPU durante audio activo.

## Regresión visual y funcional

30 vistas verificadas mediante la instancia de prueba real con perfil sintético: mediana primer cuadro 9,09 ms; máximo de preparación 21,72 ms. El control anterior tras reorganizar el código fue 8,51 ms de mediana y 21,61 ms de máximo. Las suites Go con y sin Gio y go vet aprobaron. No se publica una nueva versión.

Se ejecutó también el ensayo interactivo SMTC/WASAPI en Windows con audio silencioso: pausa física del dispositivo, reanudación desde controles multimedia, avance, anterior, carátula y cierre de sesión correctos. La prueba visual sintética completó ambos tamaños; no se modificó la apariencia Aurora.
