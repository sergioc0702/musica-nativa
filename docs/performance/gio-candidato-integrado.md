# Dictamen del candidato Gio integrado — Música Nativa

> Registro histórico de un candidato o comparación específica. Para el estado actual de 1.2.0 consulta el [resumen de rendimiento](README.md) y la [verificación del release](../releases/verification-1.2.0.md).

Fecha: 24 de diciembre de 2026. Candidato Windows x64, rama local `dot/gio-main-migration`. El código del binario compilado corresponde a `9833381f7446a45c748417f276ca02132866441b`, basado en estable 1.0.6 `c23e9bbaa762fedcf3b42861c4d10cffa5d455e9`. La edición Wails instalada y la biblioteca personal permanecen intactas.

## Resultado: APROBADO para prueba local separada

Se implementaron los apartados solicitados: biblioteca, agrupación álbum/artista, favoritos, listas, cola editable, historial y mezcla diaria, controles de audio, ecualizador de diez bandas con diez preajustes, manejo de carpetas confirmado, diagnóstico, atajos, etiquetas semánticas y estado inicial vacío; temas personalizados, duplicación, edición, fondo local limitado, borrado confirmado; lectura LRC local, sincronización línea/palabra, corrección, vista previa, guardado y exportación sin sobrescribir, búsqueda individual explícita y por lotes configurable/cancelable; compilación nativa sin Wails ni WebView2 y paquete con instalación separada, actualizador específico de Gio con comprobación SHA-256, bloqueo y respaldo del perfil, salud y rollback del ejecutable.

El fondo se elige mediante ruta local absoluta y validación JPG/PNG/WebP; no es todavía un selector visual del sistema. La versión usa páginas nativas y no reproduce exactamente todos los paneles flotantes de Wails. No se afirma paridad píxel a píxel, accesibilidad de lector de pantalla verificada ni aceptación manual de cada interacción.

## Compilación, pruebas y trazabilidad

- Frontend Wails 59/59 pruebas aprobadas, compilación TypeScript/Vite, Go test y go vet estable, compilación Wails Windows GUI de control.
- Go test -tags gio ./... y go vet -tags gio ./..., compilación Windows con recursos, comprobaciones de dependencias: Gio 0.10.3, sin Wails/WebView2 en el ejecutable nativo.
- Prueba funcional combinada sobre copia SQLite de 240 pistas WAV silenciosas y carátulas abstractas: importación y SHA original intacto, álbum/artista, reproducir/pausar, edición cola sin cambiar pista actual, preajuste Rock, favorito, playlist crear/añadir/abrir/quitar, LRC de texto de prueba sincronizado por palabras, exportar y rechazar sobrescritura, guardado, ajustes y carpeta retirados sin borrar archivo. Primer recorrido abortó al no confirmarse la eliminación de carpeta dentro del plazo; prueba aislada y repetición completa con comprobación del botón Confirmar pasaron. No se consultaron letras o canciones externas; pruebas online y de descarga usan transporte simulado.
- Prueba combinada de temas: creación y preview de PNG abstracto, aplicación, duplicación/clear, eliminación confirmada y protección tema incluido. Capturas reales, perfil de prueba.
- Instalador IExpress formado; extracción del CAB sin ejecutar setup: los tres archivos internos coinciden exactamente con ejecutable y scripts de instalación/desinstalación. Pruebas aisladas de scripts instalación/reinstalación/desinstalación y respaldo, Unicode y espacios, perfil sintético preservado. No se ejecutó el instalador en la instalación real ni se probó registro/atajos en una máquina Windows limpia.
- Actualizador: tests con HTTP simulado para activos nativos/HTTPS, SHA, rutas, rollback y bloqueo. Además se ejecutó helper real entre procesos Windows en LOCALAPPDATA/APPDATA de laboratorio: candidato válido byte-distinto con overlay inerte, señal de salud y respaldo de DB; candidato PE que sale con fallo, restauración de binario anterior SHA idéntico y snapshot retenido. No se probó descarga desde release oficial (todavía no existe release Gio). SHA-256 de repositorio verifica integridad, no firma Authenticode. Nunca restaura DB automáticamente.
- Todos los comandos de pruebas y bench finalizaron 0; no se publicó nada.

Ejecutable Windows: 19.488.768 bytes; SHA-256 31E39129D8D6E0522CE41A39789108D298F57CADFE1804CB671A50F7C804A7AA.
Instalador: 6.561.792 bytes; SHA-256 DAB6CAC0DBFB2E1A95BDE6579676AFADFD87865470A7C85F962E4209CDA3A5E1.
Ambos reportan versión 1.0.6 como candidato de desarrollo; no es una actualización publicada.

## Rendimiento de la versión integrada

Tres pares alternados completos (Wails, Gio, Gio, Wails, Wails, Gio), 240 pistas silenciosas, perfiles separados, resolución 1600×829. Sin compilaciones durante las mediciones. 48 desplazamientos por corrida; procesos completos y salida 0. Medianas del árbol de procesos, MiB:

| Fase | Wails 1.0.6, RAM privada residente | Gio integrado | Cambio |
|---|---:|---:|---:|
| Inicio | 205,81 | 48,48 | -76,45 % |
| Lista | 235,77 | 51,95 | -77,97 % |
| Reproducción | 246,93 | 55,19 | -77,65 % |
| Desplazamiento | 277,52 | 63,57 | -77,09 % |

Memoria privada comprometida: lista 393,19 → 131,67 MiB (-66,51 %); reproducción 406,86 → 133,78 (-67,12 %). Inicio hasta biblioteca lista 2058,35 → 237,99 ms (-88,44 %). CPU agregada durante reproducción 20,75 → 6,45 % de un núcleo lógico; desplazamiento 127,54 → 33,22 %; reposo en la lista 2,15 → 3,16 % (aumento absoluto 1,01 puntos). GPU compartida durante reproducción 74,84 → 7,62 MiB según contadores Windows. El objetivo de -30 % se superó en memoria privada residente y comprometida en las cuatro fases. El resultado corresponde a este equipo y fixture, no es una garantía para toda biblioteca, tema de fondo o configuración. El instrumento Wails usa CDP y Gio probe explícito con aislamiento de input; no se comparan FPS reales ni calidad auditiva a partir de este ensayo silencioso.

Evidencias locales junto al checkout: stage3-frontend-tests.log, stage3-frontend-build.log, stage3-stable-tests.log, stage3-native-build.log, stage3-installer-test.log, stage3-release-local.log, stage3-installer-extract.log, stage3-smoke.log, stage3-smoke-rerun.log, stage3-theme-smoke.log, stage3-updater-e2e.log, stage3-benchmark.log, stage3-results.log y stage3-final-results.json (SHA binario incluido). Registros por corrida stage3perf-*/result.json. Capturas dot-migration-stage3-rerun y dot-theme-stage3. Pruebas no accedieron a la biblioteca personal.

## Distribución

Candidato listo para prueba local separada. Falta confirmación del usuario y aceptación en Windows limpio antes de promoverlo como versión estable principal o publicar una release oficial. La próxima versión debe tener activos Gio específicos y versión superior a 1.0.6. Existen comandos native:build, native:test, native:package y native:verify-install. Flujo de candidato manual/PR solo prepara artefactos; no publica. El workflow GitHub adicional no se ha ejecutado en GitHub. No merge, push ni release en esta sesión.
