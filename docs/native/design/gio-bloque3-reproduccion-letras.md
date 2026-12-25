# Música Nativa Gio — bloque visual 3: reproducción y letras

25-dic-2026. Base local: 6dcde97 (bloque 2 con distribución de Inicio corregida). Rama feat/gio-ui-redesign. Sin cambios en la instalación ni publicación.

## Siete interfaces
- Cola: tarjeta de canción actual y número de posición comprobado contra el estado de la cola, botones separados de reproducción y edición, encabezado compacto para ventanas bajas. El orden filtrado sigue siendo de solo consulta y no se confunde la posición de una pista repetida.
- Ecualizador: estado y preajuste activo, diez presets, niveles centrados en bandas y frecuencias, escala real de -12 a +12 dB, con controles horizontales desplazables si falta altura. Los controles no son un analizador espectral.
- Visor de letras: carátula, metadatos, origen local, tiempo separado del texto y línea activa con resaltado palabra a palabra si existe LRC mejorado; misma plantilla en flotantes. No se inventan tiempos ni se cambia el texto persistido.
- Editor: área multilineal alineada arriba con foco, ejemplo sintético de LRC, guardar y cancelar visibles.
- Sincronización: marcas precisas en ms, modo línea/palabra, vista previa y lista agrupada; dos columnas en escritorio, una en ventana compacta. Se conservan edición, ajuste global, teclado, validación, exportación y guardado.
- Ajustes de letras: permiso de búsqueda, progreso, contadores y cancelación; ninguna búsqueda se inicia por visitar la configuración.
- Flotantes: título/icono y cuerpo nativo homogéneo; mantiene arrastre, redimensionamiento, control de orden, modo completo y cierre; EQ comparte el control de banda de la vista completa.

## Arquitectura y verificación
- native_equalizer_view.go y native_queue_view.go separan las vistas de las acciones no relacionadas de native_extras.go. native_playback_layout.go contiene geometría pura y native_playback_components.go comparte controles de ecualización, tarjeta de pista, mensajes vacíos y texto alineado. native_lyrics_editor.go separa la vista de marcas y la lista/vista previa.
- Sin cambios en motor de audio, SMTC, modelo SQLite, datos de biblioteca ni dependencias. Sin animaciones permanentes adicionales.
- Pruebas de geometría en anchuras de 284 a 1300 dp, áreas de cola compacta, duplicados, escala de EQ, filas de letras y editor adaptable; pruebas existentes de LRC, conservación de archivos, teclas y APIs.
- go test -tags gio ./..., go vet -tags gio ./... y build-native.ps1 correctos. 64 renders reales del pipeline Gio/D3D11 de ejemplo (1600×900, 900×560).
- Comprobación del ejecutable aislado con 240 WAV silenciosos: 14 páginas, reproducción, orden y filtro de cola, EQ Rock, edición de marcas por palabra y línea, exportación LRC, rechazo de sobrescritura, guardado local, preferencias y paneles flotantes. Las marcas sintéticas 100, 200 y 300 ms se verificaron en el archivo exportado. El perfil fuente no cambió (SHA-256 5BD9DF6B9B689D394C3CD67D1AD7277B8F3D8658063E6A7FF35A271D0A5D0A76).
- Validación visual y funcional con datos sintéticos, no se leyó ni escribió la biblioteca personal y no se consultaron proveedores de letras reales.

## Rendimiento

Comparación final de un par, base/nuevo, 4 s por Inicio y Lista, 12 s de reproducción, 24 desplazamientos. CPU respecto a un núcleo lógico; RAM privada residente no equivale a memoria comprometida.

| Fase | RAM privada residente base → final (MiB) | Memoria comprometida base → final (MiB) | CPU base → final (% núcleo) |
|---|---:|---:|---:|
| Inicio | 54,84 → 54,41 | 156,95 → 156,37 | 3,08 → 2,57 |
| Lista | 57,18 → 55,36 | 160,05 → 157,96 | 2,54 → 2,58 |
| Reproducción | 60,09 → 55,08 | 161,44 → 155,70 | 6,11 → 3,84 |
| Desplazamiento | 59,59 → 57,94 | 160,29 → 158,01 | 24,78 → 25,47 |

Antes del último ajuste compacto de cola se ejecutaron dos pares alternados. La RAM privada en reproducción de la base osciló entre 55,00 y 100,05 MiB; el primer proceso base fue más alto que los restantes (arranque 866 ms frente a 325–333 ms). La revisión previa del bloque osciló entre 56,43 y 57,78 MiB. Ese dato muestra variabilidad, no una mejora atribuible por sí sola al rediseño. El par final no registra incremento significativo de RAM en las fases habituales y el CPU de desplazamiento aumentó 0,69 puntos de un núcleo. Son ensayos breves, no equivalen a medir consumo con todas las ventanas abiertas, GPU ni sesiones largas.

SHA-256 base: 6D297A16FAEF7C067B9E833A56E2D17D229ED9CD22AC72F95A97B241987394E5
SHA-256 final: 01B02D214CE58F64E35CFBB16681E06C08A793031E675155596DB0136EFE6088

Capturas y perfiles de pruebas no versionados.
