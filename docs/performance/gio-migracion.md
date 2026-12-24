# Migración de Música Nativa a la interfaz Gio

Rama de desarrollo: `dot/gio-main-migration`. La versión 1.0.6 Wails permanece operativa y **no se publica ni sustituye automáticamente**.

## Compilar el front-end nativo de la aplicación principal

En el repositorio, Windows x64:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/build-native.ps1
.\bin\musica-nativa-gio.exe
```

El primer comando compila y verifica el binario nativo de la misma aplicación, sin Node, Electron, Wails ni WebView2 en el ejecutable Gio. El motor Go, SQLite, WASAPI y SMTC es compartido. `task native:build` es equivalente. La compilación y el empaquetado web siguen existiendo.

La edición nativa abre un perfil nuevo en `%APPDATA%\MusicaNativaGio\library.db`. Para **importar** las carpetas, preferencias y listas desde el perfil de la versión estable, ejecuta como acción explícita antes de abrir Gio por primera vez:

```powershell
.\bin\musica-nativa-gio.exe --import-stable
```

El importador usa una instantánea SQLite de solo lectura, nunca cambia el perfil estable ni sobrescribe un perfil Gio existente. Si ya iniciaste Gio, usa un entorno aislado para probar; no borres la base existente sin respaldo. No usa canciones ni obtiene letras en internet durante las comprobaciones.

## Criterios antes de convertir Gio en la versión por defecto

- Perfil independiente/importación preservada; navegación, búsqueda, reproducción, favoritos, playlists, cola y preferencias.
- Paridad total: vistas de álbumes/artistas, historial y mezclas, reordenación de cola, temas personalizados con imagen, editor de letra por palabra y exportación, sincronización, lotes, preajustes, diagnósticos y actualización segura.
- Accesibilidad, DPI, múltiples dispositivos, uso prolongado, rutas Unicode y pruebas de instalación/actualización sobre Windows limpio.
- Benchmark pareado de la versión completa; la mejora de 78 % corresponde al prototipo reducido, no garantiza el producto completo.

No cambiar el instalador oficial ni etiquetar una release hasta cumplir todos los criterios.


## Estado del incremento 2 (24-12-2026)

Implementados en el mismo proyecto: entrada Gio sin WebView2; script de compilación Windows con identidad e icono; importación optativa sin sobrescritura mediante instantánea SQLite; favoritos, playlists (crear, añadir, abrir, quitar y eliminación con confirmación), cola/repetición, búsqueda, agrupación de álbumes/artistas por metadatos y orden de disco; mezcla del día, historial y reanudar; letras locales/LRC guardadas y resaltado por línea; temas guardados, dispositivo, salida WASAPI y diez bandas de ecualizador.

Pruebas unitarias nuevas: copia protegida del perfil (origen intacto, destino no sobrescribible, origen inexistente), letras locales sin conexión, línea activa, agrupación y orden, mezcla diaria determinista. Pruebas Go de ambas entradas y go vet pasaron. El ejecutable nativo con recursos abrió 240 pistas sintéticas importadas, navegó álbum/artista, reprodujo silencio, pausó, marcó favorito, creó/agregó/abrió/quitó una pista de playlist, guardó LRC y abrió Ajustes por los mismos manejadores de interfaz usando probe. Se comprobó el SHA del origen antes/después. Pruebas de clic directo no concluyentes por foco de ventana; no se afirma validación manual de todas las interacciones.

Pendiente de implementación y validación: editor de temas y fondo visual; editor de sincronización por línea/palabra y exportación LRC; control explícito de búsqueda online/lotes; selección/eliminación de carpetas, preajustes de EQ, atajos/paridad visual/accesibilidad; actualizador nativo e instalador (sin dependencia WebView2). Repetir benchmark luego de paridad, validar actualización/rollback y no promover como versión estable antes de superar criterios.

### Comprobación preliminar de rendimiento del incremento 2

El escenario Wails completó una corrida: inicio 232,4 MiB, lista 258,7, reproducción 289,3 y desplazamiento 314,2 (memoria residente privada del árbol). Dos corridas Gio fueron invalidadas porque la interfaz cambió inesperadamente a Ajustes mientras el guion esperaba Canciones. Se añadió estado de página y aislamiento de entrada **solo** bajo MN_GIO_PROBE=1 y MN_GIO_BENCH_ISOLATE_INPUT=1. El diagnóstico aislado terminó correctamente con las 48 navegaciones, todos los controles de reproducción y salida 0. Gio: 109,8; 118,3; 122,9; 130,6 MiB. Es una única corrida completa comparada con una corrida anterior Wails, no el benchmark final de paridad; aproximadamente 54–58 % menos en lista/reproducción. Memoria privada comprometida: lista 404,2 → 141,2 MiB, reproducción 416,4 → 146,0 MiB. El binario de diagnóstico no aísla entrada en modo normal. La causa exacta del cambio de página durante el ensayo no fue corroborada, aunque el guion aislado no lo reprodujo. Se requiere repetir pruebas interactivas en Windows y tres pares antes de publicar.

Artefacto Windows experimental 19.0 MB, SHA-256 794CD00C18825ED18A396904E3B7E7DE8B82715F3B31E386666D9FE072B71BE2. Logs: migrationperf.log, migrationdiag.log, migrationqa.log, migrationperf-1-wails/result.json, migrationqa-1-gio/result.json. No usarlo como actualización de 1.0.6.

## Incremento final integrado (24-12-2026)

Las implementaciones pendientes del alcance solicitado se integraron en el mismo proyecto. La compilación candidata superó las pruebas de laboratorio y el benchmark de tres pares (aproximadamente 78 % menos RAM privada residente en lista y reproducción). Consulta [dictamen de candidato integrado](gio-candidato-integrado.md) para evidencias, resultados exactos y límites. El instalador separado se preparó localmente, sin publicar ni modificar la edición 1.0.6 estable.
