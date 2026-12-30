# Dominio

Los paquetes de esta carpeta contienen modelos y reglas que pueden probarse sin abrir una ventana, una biblioteca SQLite o un dispositivo de audio.

| Paquete | Qué resuelve |
| --- | --- |
| [library](library/) | Pistas, carátulas, listas e historial. |
| [collection](collection/) | Búsqueda, orden, agrupación, mezcla diaria y recomendaciones a partir de listas de pistas. |
| [playback](playback/) | Estado de reproducción, modos de repetición y descripción de dispositivos. |
| [lyrics](lyrics/) | Texto, tiempos de línea y palabra, sincronización y validación LRC. |
| [artwork](artwork/) | Identificadores, límites de imagen y validación de datos codificados. |
| [themes](themes/README.md) | Identidad persistente, catálogo, colores y validación de borradores de temas. |

Las lecturas de disco pertenecen al [escáner](../backend/scanner/), al [lector LRC](../backend/lyricsfile/) y al [lector de imágenes](../backend/themeimage/). La tipografía, la geometría de pantallas y el dibujo viven en el [frontend](../frontend/README.md).

Prueba el dominio desde la raíz con `go test ./internal/domain/...`.
