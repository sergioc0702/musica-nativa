# Letras avanzadas en Gio

En Letras, **Sincronizar** abre un borrador local. Pega texto o LRC completo, selecciona Línea o Palabra y marca la posición de la pista en reproducción (M/W cuando el foco no está en un campo de texto). Anterior/Siguiente cambia la selección; ±100 ms, tiempo exacto y desfase global permiten corregir marcas. Una vista previa indica lo ya cantado y lo pendiente. Guardar exige marcas completas, en orden y dentro de la duración conocida. En reproducción, las letras LRC mejoradas muestran palabras completadas y pendientes con colores distintos.

**Exportar LRC** pide una ruta absoluta del archivo nuevo; solo acepta .lrc y no sobrescribe. Guarda los tiempos como LRC normal o mejorado según el borrador. El botón Cerrar conserva el borrador de la pista mientras permanezca como borrador actual; Descartar elimina solo ese borrador y no la letra guardada.

**Ajustes → Letras: búsquedas y lotes** controla la preferencia y permite iniciar/cancelar una búsqueda en toda la biblioteca. La búsqueda individual se activa explícitamente desde Letras. Abrir Letras solo lee datos locales y caché. Se reutiliza el servicio compartido, sus comprobaciones de metadatos y su protección de letras manuales. La búsqueda por lotes se ejecuta en segundo plano; el progreso aparece en Ajustes de letras.

Pruebas del módulo: modelos de tiempo, palabras UTF-8, exportación sin sobrescribir, rechazo de LRC parcial y marcas inválidas, guardado de SQLite, vista compacta y acciones reales del manejador contra servicio HTTP simulado. No se consultaron letras externas ni una biblioteca personal. Los controles de ratón y la integración visual del instalador se validan junto con la aplicación combinada.
