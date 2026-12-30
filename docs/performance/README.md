# Rendimiento de Música Nativa Gio

Las mejoras incorporadas en 1.2.0 priorizan reducir trabajo en reposo, evitar copias y decodificaciones innecesarias y conservar la calidad visual y de audio. Las cifras siguientes corresponden a pruebas de candidatos cuyos cambios se integraron en 1.2.0, **no a un nuevo benchmark del binario descargado de GitHub**.

## Resumen de mediciones

Windows x64, AMD Ryzen 5 5500U, Radeon Vega 7, 16 GiB. Perfiles aislados, biblioteca de 240 WAV silenciosos y carátulas sintéticas, salvo donde se indique.

| Comparación | Antes | Después | Fuente |
| --- | ---: | ---: | --- |
| CPU total del equipo en reposo (%) | 0,196 | 0,042 | [Energía y memoria temporal](gio-energia-memoria-2026-12-25.md) |
| CPU total del equipo en pausa (%) | 0,217 | 0,042 | [Energía y memoria temporal](gio-energia-memoria-2026-12-25.md) |
| Asignaciones por operación sin cambios de cola (10.000 pistas) | 9.026.859 bytes | 0 bytes | [Microbenchmark](gio-energia-memoria-2026-12-25.md) |
| Memoria privada comprometida (retorno a Inicio; portadas 768 × 768) | 164,3 MiB | 156,2 MiB | [Carátulas y fuentes](gio-ram-caratulas-fuentes-2026-12-25.md) |
| Memoria privada comprometida (retorno a Inicio; portadas 3000 × 3000) | 314,9 MiB | 215,7 MiB | [Carátulas y fuentes](gio-ram-caratulas-fuentes-2026-12-25.md) |
| Pico de memoria privada comprometida, mismas portadas grandes | 325,6 MiB | 251,7 MiB | [Carátulas y fuentes](gio-ram-caratulas-fuentes-2026-12-25.md) |
| Pico de conjunto de trabajo, mismas portadas grandes | 288,4 MiB | 195,9 MiB | [Carátulas y fuentes](gio-ram-caratulas-fuentes-2026-12-25.md) |

En la última comprobación del candidato optimizado se ejecutaron 30 rutas de interfaz, con tiempo máximo observado hasta el primer estado listo de aproximadamente 29,77 ms. De 116 capturas sintéticas, 107 coincidieron byte por byte con el candidato previo y las otras nueve variaron en menos del 0,015 % de sus píxeles. Estas pruebas no son una medición de FPS ni de latencia del monitor.

Los datos de energía y RAM comparan versiones distintas a través de incrementos sucesivos. No se deben sumar porcentajes ni presentar los resultados de una biblioteca de prueba como una cifra garantizada para cualquier equipo. La primera optimización de energía redujo asignaciones temporales, pero aumentó la memoria privada total en su única comparación completa; la optimización posterior de fuentes y carátulas redujo dicha memoria en su propia comparación.

## Qué mide cada cifra

- **Memoria privada comprometida:** memoria privada que Windows reserva/compromete para el proceso, no equivale necesariamente a RAM física.
- **Conjunto de trabajo:** memoria residente del proceso en ese instante, que puede incluir páginas compartidas. No sumar a memoria privada comprometida.
- **Heap de Go:** memoria administrada por Go; no abarca las asignaciones de Windows, controlador gráfico ni toda la memoria de otros procesos.
- **Asignaciones por comando:** tráfico temporal del asignador de Go en un microbenchmark. Un ahorro de bytes por operación no significa que la RAM estable baje en ese mismo valor.
- **CPU:** tiempo de CPU con la normalización indicada en cada informe. Las cifras de un núcleo lógico no son comparables directamente con el porcentaje de todos los procesadores.
- **Batería/GPU/FPS:** no se ha medido directamente el consumo de batería ni el impacto en FPS de juegos. Una caída de CPU en reposo no garantiza un porcentaje concreto de autonomía.

Se conservan resoluciones y algoritmo de miniaturas; el binario de producción no fuerza el recolector ni manipula el conjunto de trabajo para aparentar menor uso.

## Reproducibilidad

Usa un perfil sintético y una copia idéntica para antes/después. Mantén equipo, resolución, biblioteca, modo de salida, tema, secuencia de navegación y duración constantes; evita compilaciones o tareas pesadas durante la medición. Registra el commit, hashes de ejecutables y fixture, resultado, memoria y CPU. Repite suficientes corridas para distinguir variabilidad de una mejora.

Para comprobar el ahorro de asignaciones al cambiar el volumen y otras acciones sin alteración de cola:

```powershell
go test -tags gio ./internal/frontend/window -run '^$' -bench '^BenchmarkNativeUnchangedQueueAfterCommand$' -benchmem
```

Los comandos para la instrumentación opcional, las capturas sintéticas y SMTC están en [desarrollo y pruebas](../development.md).

## Informes históricos

- [Memoria de 1.0.6](memoria-1.0.6.md)
- [Candidato Gio integrado del 24 de diciembre](gio-candidato-integrado.md), comparado con Wails 1.0.6.
- [Latencia de interfaces del 25 de diciembre](gio-latencia-interfaces-2026-12-25.md), con [datos](gio-latencia-interfaces.csv) y [muestras](gio-latencia-muestras.csv).
- [Optimización de clics y comparativa](gio-optimizacion-2026-12-25.md), con [comparativa](gio-optimizacion-comparativa-2026-12-25.csv) y [clics](gio-latencia-clics.csv).
- [Optimización de energía y memoria temporal](gio-energia-memoria-2026-12-25.md).
- [Reducción de RAM de carátulas y fuentes](gio-ram-caratulas-fuentes-2026-12-25.md).
- [Verificación de la release e instalación oficial 1.2.0](../releases/verification-1.2.0.md).

Los resultados y limitaciones se mantienen como registros históricos; los archivos temporales de prueba no se distribuyen ni se incluyen en esta documentación.
