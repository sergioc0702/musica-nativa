# Dictamen de rendimiento de navegación Gio — 25 de diciembre de 2026

> Registro histórico de un candidato o comparación específica. Para el estado actual de 1.2.0 consulta el [resumen de rendimiento](README.md) y la [verificación del release](../releases/verification-1.2.0.md).

**Candidato:** 9502864, ejecutable SHA-256 a6bc16b81356ccb84a8e494024327a4660f439f6823bc09bc14bd59186dc948a. Windows x64 local, Ryzen 5 5500U (12 hilos lógicos), Vega 7 integrada, 16 GB RAM, tamaño cliente 1580 × 809 px. Pruebas en perfiles aislados; no se cambió el perfil personal ni la aplicación instalada.

## Resumen ejecutivo

- **150 aperturas** de 30 vistas y estados (primera visita y cuatro reaperturas) en el binario exacto. Primer fotograma completado: mediana 7.9 ms; P95 13.2 ms; máximo 29.9 ms. Arranque hasta biblioteca lista: 768 ms (una medición).
- **90 pruebas instrumentadas**, misma biblioteca de 240 pistas, 60 portadas, 3 listas, 240 letras, usando 60 portadas locales de mayor tamaño para representar la carga real (media 181 KB, máximo 390 KB); sin copiar nombres ni letras personales al informe. Primera visita: álbumes tardó 576 ms en completar las imágenes, Inicio 332 ms, Artistas 191 ms. Con caché caliente se redujo de forma sustancial.
- **Defecto reproducido:** seis recorridos de botones internos avanzan al estado siguiente durante el mismo dibujo pero no piden un fotograma nuevo cuando la música está pausada. Seis de seis no mostraron el destino en 1.200 ms; al forzar una actualización, aparecieron inmediatamente. Reproduciendo, los eventos periódicos ocultan el defecto y añaden unos 109–136 ms.
- **Corrección experimental** (solo binario de prueba, no integrada): solicitar otro fotograma cuando la página dibujada difiere del estado final. Los seis recorridos pausados pasan de >1.200 ms a 6,8–13,8 ms y los seis durante reproducción pasan a 7,3–12,8 ms. 18/18 recorridos verificados en el candidato experimental sin espera de 1.200 ms.

## Metodología

1. Sonda opt-in interna, llamada por canal local, ejecuta la misma lógica de navegación y responde después de Frame. Mide tiempo de comando a entrega del primer fotograma, no es una medición de fotodiodo de latencia del monitor ni incorpora la latencia de un clic físico.
2. La variante instrumentada registra tiempos de drenaje, acción, dibujo, entrega y número de portadas visibles faltantes; verifica la disponibilidad de letras locales, contenido de una playlist de 12 pistas y portadas hasta su primer fotograma completo. Los sondeos periódicos introducen granularidad de aproximadamente 25 ms. Los tiempos de primera visita no representan un arranque de proceso independiente por cada vista; las precargas de pantallas anteriores pueden beneficiar la siguiente.
3. Para validar la ruta del usuario, se activaron los Clickable reales mediante su método Click() en la aplicación instrumentada, primero sin reproducción y luego con WAV silenciosos. El renderizado del contenido se registró independientemente del estado de navegación. Durante 1.200 ms no se enviaron otros comandos; si el destino no aparecía, un status explícito solicitó un nuevo fotograma. No se usó el mouse del usuario. Una medición por recorrido/modo; no se debe generalizar como distribución multi-ronda.
4. Windows Get-Process se muestreó aproximadamente cada 150–200 ms. Durante la primera visita se sostuvo la vista 650 ms para estimar CPU y memoria. La RAM es working set total (no RAM privada residente mostrada anteriormente) y la memoria privada comprometida se reporta aparte. Las capturas son cortas, el uso de memoria acumula cachés durante la sesión y la CPU se expresa sobre un núcleo lógico.
5. Las búsquedas de letras por Internet, apertura de diálogos del sistema, descarga de versiones remotas e instalación no se ejecutaron: no son latencia local de interfaz. Se probó la vista de actualizaciones sin consultar red.

## Resultados por vista

| Vista | Primer fotograma, primera visita (ms) | Mediana reapertura (ms) | Máximo primer fotograma (ms) | Primera visita con portadas/datos (ms) | CPU núcleo, breve sostén (%) | RAM residente total (MiB) |
|---|---:|---:|---:|---:|---:|---:|
| Inicio | 13.2 | 11.0 | 15.2 | 331.7 | 7.4 | 101.3 |
| Canciones | 7.2 | 9.2 | 9.9 | 9.4 | 9.0 | 102.9 |
| Álbumes | 11.8 | 10.0 | 11.8 | 576.2 | 40.0 | 103.1 |
| Detalle álbum | 7.1 | 6.8 | 8.9 | 50.3 | 25.0 | 103.8 |
| Artistas | 13.2 | 10.0 | 13.2 | 191.1 | 3.1 | 105.7 |
| Detalle artista | 11.3 | 8.4 | 11.3 | 95.4 | 12.6 | 107.3 |
| Favoritos | 10.5 | 9.0 | 10.5 | 95.7 | 9.3 | 107.7 |
| Playlists | 8.0 | 5.5 | 8.0 | 49.5 | 3.1 | 106.7 |
| Detalle playlist | 5.2 | 3.3 | 5.2 | 11.9 | 3.1 | 106.9 |
| Buscar canciones | 6.5 | 5.6 | 7.4 | 7.1 | 0.0 | 107.2 |
| Cola | 6.5 | 8.3 | 11.5 | 7.7 | 0.0 | 107.2 |
| Ecualizador | 9.3 | 6.9 | 9.3 | 6.9 | 0.0 | 107.7 |
| Letras completas | 4.3 | 2.9 | 4.3 | 10.0 | 9.3 | 107.9 |
| Editor de sincronización | 15.4 | 10.4 | 15.4 | 13.9 | 0.0 | 109.9 |
| Editor por palabra | 7.1 | 6.4 | 7.7 | 7.6 | 6.2 | 110.3 |
| Preferencias de letras | 3.8 | 2.9 | 3.8 | 4.6 | 3.1 | 111.1 |
| Ajustes | 8.6 | 6.6 | 8.6 | 9.3 | 3.1 | 113.0 |
| Temas | 10.3 | 9.7 | 29.9 | 10.8 | 9.3 | 113.8 |
| Crear tema | 9.1 | 6.8 | 9.1 | 9.6 | 0.0 | 114.1 |
| Editar/duplicar tema | 7.4 | 7.7 | 8.2 | 8.0 | 0.0 | 114.4 |
| Carpetas | 22.5 | 3.4 | 22.5 | 5.3 | 3.1 | 114.9 |
| Diagnóstico | 5.5 | 4.1 | 5.5 | 6.0 | 3.1 | 116.1 |
| Atajos | 12.5 | 7.2 | 12.5 | 8.4 | 0.0 | 117.4 |
| Actualizaciones (local) | 9.2 | 4.4 | 9.2 | 7.1 | 4.6 | 117.5 |
| Letras flotantes | 7.4 | 8.1 | 9.3 | 18.0 | 12.3 | 117.9 |
| Cola flotante | 10.7 | 10.5 | 12.8 | 10.5 | 9.2 | 118.4 |
| Ecualizador flotante | 10.4 | 9.3 | 10.4 | 10.4 | 3.1 | 118.9 |
| Tres paneles flotantes | 20.3 | 13.1 | 20.3 | 13.9 | 21.5 | 122.3 |
| Menú compacto | 8.2 | 7.9 | 8.4 | 8.5 | 3.1 | 122.6 |
| Panel reproducción lateral | 8.5 | 8.6 | 9.6 | 9.6 | 6.2 | 122.8 |

En toda la secuencia del binario actual, 259 muestras: RAM residente total mediana 122.6 MiB, máximo 139.7 MiB; privada comprometida mediana 211.4 MiB, máximo 228.8 MiB. CPU media 17.2% de un núcleo, aproximadamente 1.43% de toda la capacidad lógica. No se compara directamente con la lectura previa de RAM privada residente.

## Reproducción del fallo y comparación

| Recorrido | Pausado, actual | Pausado, experimento | Reproduciendo, actual (ms) | Reproduciendo, experimento (ms) |
|---|---:|---:|---:|---:|
| Menú lateral a Ajustes | 11.7 ms | 10.1 ms | 7.2 | 6.1 |
| Ajustes a Actualizaciones | > 1200 ms; sin repintado | 9.0 ms | 135.8 | 9.5 |
| Ajustes a Carpetas | > 1200 ms; sin repintado | 7.8 ms | 112.2 | 9.1 |
| Ajustes a Temas | > 1200 ms; sin repintado | 13.8 ms | 125.2 | 12.8 |
| Temas a Crear tema | > 1200 ms; sin repintado | 10.1 ms | 117.9 | 9.2 |
| Temas a Ajustes | > 1200 ms; sin repintado | 7.3 ms | 108.8 | 7.3 |
| Diagnóstico a Ajustes | > 1200 ms; sin repintado | 6.8 ms | 118.4 | 7.3 |
| Menú lateral a Álbumes | 10.9 ms | 11.5 ms | 11.8 | 9.7 |
| Menú lateral a Inicio | 10.5 ms | 10.8 ms | 18.6 | 11.6 |

## Análisis causal y prioridad

1. **P0 — invalidación al cambiar de vista:** adaptar el bucle de cuadros para solicitar uno adicional cuando una interacción dentro del dibujo altera el estado visual que ya se había renderizado. Considerar también apertura/cierre de paneles y cambios internos de letras/editores; comprobar que un estado estable no genera cuadros continuamente. Es la causa probada del retardo de interacción y no una falta de potencia del equipo.
2. **P1 — portadas:** la carga actual consulta SQLite, decodifica la imagen completa y redimensiona por tamaño, en un solo trabajador asíncrono. El primer cuadro de Álbumes cargó 17 imágenes faltantes; el dibujo inicial tomó solo 5,0 ms pero el contenido tardó aproximadamente 576 ms. Conservar miniaturas ligeras por tamaño, priorizar las visibles y limitar trabajo concurrente para no incrementar memoria. Repetir prueba fría y caliente con portadas locales de tamaño equivalente.
3. **P2 — cachés y memoria:** retener solo las variantes de iconos/portadas que se usan y acotar recursos. La navegación rápida y las múltiples vistas eleva la memoria residente por cachés; medir retención y heap tras ciclos prolongados antes de afirmar que hay fuga o que se resolvió.
4. Al incorporar cambios, volver a correr el conjunto completo, pausado/reproduciendo, y comprobar los percentiles, el trabajo en reposo, carga real de imágenes y que se preservan las 30 vistas/estados.

**Dictamen:** la aplicación no está limitada principalmente por el tiempo de construir una vista, sino por la espera de un fotograma de actualización y por la carga inicial de portadas. La corrección de repintado se verificó en una variante experimental; la rama funcional permanece sin cambios en esta auditoría.

Datos: [resumen por vista](gio-latencia-interfaces.csv), [240 muestras](gio-latencia-muestras.csv), [recorridos mediante clic](gio-latencia-clics.csv).
