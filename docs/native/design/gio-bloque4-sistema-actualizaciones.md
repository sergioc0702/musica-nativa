# Música Nativa Gio — bloque visual 4: sistema, personalización y actualizador

25-dic-2026. Base local: 35d51b9 (bloque 3). Rama feat/gio-ui-redesign. Sin publicar ni reemplazar la instalación personal.

## Diseño y funciones
- Ajustes: tarjetas por secciones de aplicación, biblioteca, apariencia, audio y sistema; indicadores de selección, todos los dispositivos, modos WASAPI y temas.
- Actualizaciones: página nativa accesible desde la primera sección de Ajustes; versión actual, versión candidata, tamaño si corresponde, estado y hora de última comprobación. Buscar no descarga ni instala. Para aplicar se requiere una segunda acción de confirmación, vinculada a la versión exacta vista. Los estados de comprobación, descarga/verificación y reinicio bloquean acciones concurrentes. No se simula un porcentaje de descarga.
- Galería: paletas representadas en una miniatura nativa inspirada en el esquema real de la interfaz. Las imágenes de fondo de galerías inactivas no se cargan para mantener el límite de caché; se muestra el estado de fondo local y la vista previa en el editor. El editor permite editar, validar, previsualizar y guardar colores e imagen, con los límites de archivos existentes.
- Carpetas: nombre y ruta, gestión con confirmación y cancelación, sin eliminación de archivos.
- Diagnóstico: totales de canciones, carpetas y dispositivos, modo de salida, estado y avisos de escaneo, progreso solo con total conocido.
- Atajos: grupos de teclas con texto centrado y controles de sincronización. Estados vacíos y avisos con acciones coherentes; confirmaciones de playlist, tema y carpeta conservan el requisito de doble acción.
- Implementación separada: native_settings_layout.go (geometría), native_settings_view.go (ajustes y actualización), native_theme_view.go (galería y editor), native_system_views.go (carpetas, diagnóstico y atajos), native_update_ui_windows.go (estado de actualización y enlace con el motor). Se conserva el mecanismo existente de HTTPS, SHA-256, PE, lock, copia SQLite y rollback; no se agregan dependencias ni se modifica el esquema.

## Verificación
- Regresión de geometría, estados/versión, exclusión de operaciones concurrentes y prueba real de eventos Gio de primer clic y cancelación sin iniciar descarga. Pruebas de activos oficiales, rechazo de hash incorrecto y rollback conservadas.
- Render del pipeline nativo a 1600×900 y 900×560, ejemplos sintéticos de colores, diagnóstico, confirmación y actualización. La versión v99.0.0 mostrada en las imágenes es una oferta de prueba, no una publicación.
- Ejecutable con perfil de prueba separado de 240 WAV silenciosos. Navegación, reproducción, consulta explícita real del canal GitHub (sin versión estable Gio posterior a 1.1.0 en la prueba), creación, previsualización de fondo, persistencia, aplicación, modificación, eliminación con confirmación de tema, eliminación con confirmación de carpeta sin tocar el WAV original. Base fuente y archivo de audio intactos.
- Suite final: go test -tags gio ./..., go vet -tags gio ./..., build-native.ps1 y test-native-install.ps1 correctos, instalador/reinstalación/desinstalación aislados con ruta con espacios y ñ.
- Prueba adicional del helper nativo sin red: se preparó una instalación y perfil aislados, con ejecutable base y candidato compilados localmente y SHA-256 calculado localmente (sin descargar el manifiesto en esa prueba). El helper real esperó al padre, verificó candidato PE/hash, sustituyó el ejecutable, inició Gio y esperó su primer frame saludable. Se verificó hash del candidato instalado, hash de respaldo previo, retirada del lock y snapshot SQLite con integrity_check OK y 240 pistas. Se detuvo únicamente el proceso de la instalación aislada. No fue una actualización desde una release posterior real (no existe otra estable en la consulta); no se tocó la instalación personal.
- 90 capturas nativas con datos sintéticos; capturas y perfiles no se versionan.

## Rendimiento
Comparación final de un par base/nuevo, Inicio y Lista 4 s, reproducción 12 s y 24 desplazamientos. RAM privada residente y memoria privada comprometida son métricas distintas; CPU expresada como porcentaje de un núcleo lógico.

| Fase | RAM privada residente base → final (MiB) | Memoria comprometida base → final (MiB) | CPU base → final (% núcleo) |
|---|---:|---:|---:|
| Inicio | 68,24 → 57,99 | 158,67 → 148,47 | 4,60 → 2,06 |
| Lista | 69,21 → 58,99 | 160,28 → 150,17 | 2,04 → 1,53 |
| Reproducción | 67,55 → 56,97 | 158,08 → 146,34 | 8,61 → 5,30 |
| Desplazamiento | 66,68 → 59,68 | 161,60 → 148,55 | 28,38 → 29,63 |

Dos pares preliminares antes de centrar el texto del estado sin actualización: RAM privada de la base en reproducción 50,63–95,88 MiB y candidato 51,55–60,52 MiB. La gran variabilidad de arranque/residencia evita atribuir toda diferencia al rediseño. En el par final la RAM privada reproduciendo fue 56,97 MiB; el coste de desplazamiento subió 1,25 puntos de un núcleo y el arranque de este proceso pasó de 418 a 855 ms. Pruebas breves, no acreditan latencia de inicio universal, GPU/FPS ni consumo en sesiones largas.

SHA-256 base: 01B02D214CE58F64E35CFBB16681E06C08A793031E675155596DB0136EFE6088
SHA-256 preliminar: 0AF4B6EB66B4FD09F3D5E7B6DE0721736E50B65A4A489108178E76C32D18D288
SHA-256 final: 748F27ADCCCBCBCAA84C89677B37E38AF4E40E7FECEB1AB562A9317D45121C0E
SHA-256 perfil sintético fuente: 5BD9DF6B9B689D394C3CD67D1AD7277B8F3D8658063E6A7FF35A271D0A5D0A76
