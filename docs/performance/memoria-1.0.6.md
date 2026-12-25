# Verificación independiente de Música Nativa 1.0.6

> Registro histórico de un candidato o comparación específica. Para el estado actual de 1.2.0 consulta el [resumen de rendimiento](README.md) y la [verificación del release](../releases/verification-1.2.0.md).

Base de integración: 700667ecf3f2839863cbe16476bd01aca76f8c99. La comparación de rendimiento aísla el efecto de la optimización sobre la interfaz integrada de OpenCode, no compara directamente contra el instalador 1.0.5.

## Método
Windows, Ryzen 5 5500U, 16 GB. Biblioteca sintética de 240 WAV silenciosos de 60 segundos y 60 carátulas PNG abstractas de 768×768. Cada ejecución copia la base de datos y usa un perfil WebView2 nuevo; mismo tamaño de ventana, orden y acciones. Cinco muestras por fase, mediana por ejecución. Ejecutables de medición con la misma instrumentación CDP; compilación y medición no simultáneas. El ejecutable de distribución no incluye CDP. Las cifras corresponden al árbol de procesos; memoria privada residente (WS privado) y memoria privada comprometida son métricas distintas. Los valores dependen de la presión de memoria del sistema.

| Ejecución | Inicio WS / comprometida | Lista WS / comprometida | Reproducción WS / comprometida |
|---|---:|---:|---:|
| Base 1 | 143.2 / 310.8 | 185.3 / 347.3 | 212.2 / 379.5 |
| Base 6 | 138.0 / 319.6 | 189.2 / 361.9 | 219.4 / 414.2 |
| Base 8 | 186.7 / 329.5 | 221.2 / 365.9 | 277.6 / 411.7 |
| Candidato final 7 | 168.7 / 313.8 | 196.9 / 343.6 | 252.8 / 398.4 |
| Candidato final 9 | 134.1 / 308.1 | 163.5 / 329.0 | 208.1 / 374.1 |

Todas las cifras en MiB. Medianas de ejecuciones: lista, memoria privada comprometida 361.9 → 336.3 MiB (−7.1 %); WS privado 189.2 → 180.2 MiB (−4.8 %). Inicio y reproducción: memoria comprometida −2.7 % y −6.2 %, pero WS privado +5.7 % y +5.1 % al tomar todas las ejecuciones. La base cercana (8) estaba más alta; no se garantiza ahorro residente universal. La variación entre ejecuciones es importante.

Lista: 240 filas → 22; elementos DOM totales 7460 → 922 (−87.6 %); altura de desplazamiento exactamente 13983 px. Se alcanzó la última pista y se comprobó la misma disposición visual. Las miniaturas se limitan a las filas pequeñas; se conserva la carátula original en el reproductor y en las vistas grandes. Se descartó la aplicación global de miniaturas tras detectar mayor consumo de inicio en esa variante.

## Verificaciones
- npm test: 59 de 59; compilación TypeScript/Vite correcta.
- go vet -p 3 ./... y go test -p 3 ./... correctos.
- TestWindowsMediaSessionEndToEnd: reproducción, pausa, cambio de pista, carátula y cierre de sesión correctos.
- Parche malgo: TestLogDuringDeviceEnumerationDoesNotDeadlock aprobado.
- Prueba real en Wails: 240 pistas, reproducción de WAV silencioso, cola y selección de última pista, pausa, favorito, creación de playlist, letra local y apertura del editor de sincronización. Sin errores de página.
- Preparación oficial del paquete 1.0.6 correcta, SHA256SUMS coincidente y arranque del ejecutable de producción en perfil aislado verificado; ventana respondía.
- Sin modificar biblioteca personal ni instalar la versión de prueba sobre la versión existente.

Resultado: mejora clara del tamaño de las listas y reducción de memoria privada comprometida en el ensayo; reducción de RAM residente no garantizada en todas las fases. No se afirma un ahorro fijo ni un resultado generalizable a todas las bibliotecas.