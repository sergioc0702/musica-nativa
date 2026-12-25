# Letras y sincronización en Gio 1.2.0

Gio admite letras de texto normal, LRC sincronizado por línea y LRC mejorado con marcas de palabra. Las letras guardadas y las preferencias se conservan en el perfil SQLite, independientemente de la canción original.

## Ver y editar letras

Pulsa el icono **Letras** del reproductor inferior para abrir el panel flotante. Usa **Vista** para abrir el editor y las herramientas completas. La vista utiliza la pista actual o la selección, según el contexto.

- Si la letra tiene tiempos sincronizados, se resalta la línea activa siguiendo el tiempo de reproducción; el LRC mejorado también distingue las palabras completadas y pendientes.
- Puedes guardar texto local o un LRC completo. El editor no modifica los archivos de audio.
- La vista normal solo lee datos locales y caché. Abrirla no ejecuta una búsqueda online.

## Sincronizar por línea o palabra

1. En la vista completa de Letras, abre **Sincronizar**.
2. Pega el texto de la letra o un LRC completo en el borrador local.
3. Selecciona **Línea** o **Palabra** y reproduce la pista.
4. Marca la posición correspondiente del reproductor; también puedes usar M/W si el foco no está en un campo de texto.
5. Usa Anterior/Siguiente para cambiar la selección, los controles de ±100 ms, el tiempo exacto o el desfase global para corregir marcas.
6. Revisa la vista previa durante la reproducción y guarda la letra.

Guardar una sincronización exige marcas completas, en orden y dentro de la duración conocida. Cerrar el editor conserva el borrador de la pista mientras siga siendo el borrador actual. **Descartar** elimina únicamente ese borrador, no la letra ya guardada.

## Exportación LRC

**Exportar LRC** solicita la ruta absoluta de un archivo nuevo con extensión `.lrc`. No sobrescribe archivos existentes.

- Modo línea: guarda marcas LRC al inicio de cada línea.
- Modo palabra: guarda LRC mejorado con marcas internas de palabra.
- La exportación valida orden, integridad, extensión y tamaño. Un borrador parcial o inválido no se exporta.
- La exportación y el guardado local no requieren conexión.

## Búsquedas voluntarias en LRCLIB

Ve a **Ajustes → Letras** para activar o desactivar la búsqueda en línea. La búsqueda por pista se inicia explícitamente desde la vista Letras. La búsqueda masiva se inicia o cancela desde los ajustes de letras y muestra su progreso.

Para buscar coincidencias, la aplicación envía metadatos de las canciones (título, artista, álbum o duración, según la consulta) a [LRCLIB](https://lrclib.net); no envía el audio original ni la ruta del archivo. Prioriza resultados sincronizados y comprueba las coincidencias. No todas las letras tienen una coincidencia fiable; un resultado no encontrado es posible. Las letras manuales existentes se protegen contra la sobrescritura de búsquedas masivas.

## Verificación

Las pruebas de este módulo cubren modelos de tiempo, palabras Unicode, guardado en SQLite, exportación sin sobrescritura, rechazo de LRC parcial y marcas inválidas, flujos de edición y cancelación de lotes. Las pruebas online usan transporte HTTP simulado con metadatos sintéticos, no una biblioteca personal. El [manual de uso](usage.md) contiene los demás controles, y la [verificación 1.2.0](../releases/verification-1.2.0.md) documenta el lanzamiento y la conservación del perfil.
