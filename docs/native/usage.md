# Manual de uso de Música Nativa Gio 1.3.0

Música Nativa es un reproductor de archivos locales para Windows. Puede funcionar sin Internet una vez instalado; las consultas de nuevas versiones y las búsquedas de letras en línea necesitan conexión.

## Primeros pasos

1. Instala la edición Gio siguiendo la [guía de instalación](install-update.md).
2. Abre Música Nativa Gio y pulsa **Añadir música** en la parte superior.
3. Selecciona una carpeta con archivos MP3, WAV o FLAC. La biblioteca registra sus metadatos y portadas disponibles sin copiar ni alterar la música.
4. Espera a que termine el escaneo. Usa **Ajustes → Diagnóstico** para revisar avisos si faltan pistas.

Puedes registrar más de una carpeta. **Ajustes → Carpetas de música → Gestionar** permite añadirlas, refrescar el catálogo o quitar una ubicación con confirmación. Quitar una carpeta deja de mostrar sus canciones, pero no borra los archivos. Si cambias archivos fuera de la aplicación, usa **Actualizar biblioteca**.

## Navegar y organizar

| Sección | Para qué sirve |
| --- | --- |
| Inicio | Continuar la escucha, reproducir toda la música, favoritas, mezcla diaria, recientes, ranking de escuchas, álbumes y artistas. |
| Canciones | Lista de pistas con portada, título, artista, álbum, duración y favorito. Usa los controles de orden para organizarla. |
| Álbumes / Artistas | Explorar la colección mediante fichas agrupadas por metadatos; ver las canciones de una selección. |
| Favoritos | Acceso a las canciones marcadas con un corazón. |
| Playlists | Crear listas, abrirlas y añadir o quitar canciones; borrar una lista no elimina sus archivos. |
| Buscador | Buscar en la biblioteca por título, artista o álbum. Ctrl + K enfoca el campo. |

La barra lateral puede plegarse en ventanas suficientemente amplias. El botón de disco del encabezado muestra u oculta el panel contextual. Cuando eliges una pista, **Detalles** muestra portada, metadatos, enlaces a artista y álbum si están disponibles, información del archivo y recomendaciones locales del mismo artista. No necesitas conexión para estas recomendaciones.

## Reproducir y controlar la cola

Selecciona una canción y usa Enter, o pulsa su control de reproducción. El reproductor inferior contiene reproducción/pausa, anterior/siguiente, aleatorio, repetición, favorito, barra de progreso y volumen. Puedes buscar una posición de la pista arrastrando su progreso.

Los iconos de **Letras, Cola y Ecualizador** del reproductor inferior abren paneles flotantes. Arrastra desde su encabezado para moverlos, usa **Vista** para abrir la pantalla completa y la X para cerrarlos.

En la vista de Cola puedes seleccionar una pista, reproducirla, subirla, bajarla o quitarla del orden. Desactiva el modo aleatorio y elimina la búsqueda activa antes de reordenar. Quitar una pista de la cola no borra la canción de la biblioteca. Las acciones contextuales sobre la portada permiten añadir a la cola o a una playlist.

## Audio

En **Ajustes → Reproducción**:

- **Salida compartida:** permite escuchar otros sonidos de Windows y es la opción recomendada para uso habitual y compatibilidad multimedia.
- **Salida exclusiva:** reserva el dispositivo durante la salida de audio; puede impedir que otras aplicaciones lo utilicen.
- **Dispositivo de salida:** selecciona el dispositivo de Windows o uno específico si está disponible.
- **Ecualizador:** activa, desactiva o restablece el ecualizador de diez bandas, elige un preajuste o ajusta las bandas en dB.

El reproductor publica su sesión multimedia a Windows (SMTC), permitiendo que los controles globales y otras aplicaciones compatibles detecten la pista. No se necesita activar un servicio web de reproducción. La salida se suspende cuando no se usa y se reactiva al reproducir.

## Temas y fondos

**Ajustes → Tema** permite elegir Estándar, Brutalista, Terminal, Mixtape o Vaporwave. **Ajustes → Paleta de colores** muestra solamente las paletas del diseño activo. Al cambiar de diseño se recuerda automáticamente la última paleta de cada familia. Estándar conserva Nocturno, Aurora verde, Cobalto y Aurora escritorio; los nuevos perfiles permanecen en Aurora escritorio. Las cuatro familias adicionales incluyen seis paletas cada una.

- Selecciona un tema para aplicarlo de inmediato.
- Usa **Crear paleta** o copia una paleta incluida para personalizar los colores del diseño. Los temas incluidos están protegidos contra sobrescritura o eliminación.
- Introduce un nombre de 1 a 32 caracteres y colores hexadecimales `#RRGGBB` para fondo, superficie, texto, texto secundario y acento.
- Si quieres un fondo personalizado, introduce una ruta absoluta local a una imagen JPG, PNG o WebP de hasta 8 MiB y 16 millones de píxeles. Previsualiza, guarda y aplica el tema. El fondo almacenado se conserva dentro del perfil.
- Puedes retirar la imagen o eliminar un tema propio con confirmación.

Aurora escritorio usa degradados estáticos. Brutalista incorpora un diseño nativo independiente de su paleta: Aurora industrial, Grafito / Cal, Impacto, Hielo / Acero, Óxido y Monocromo. Selecciona cualquiera en la galería; aparece **Escena** en el menú o en Inicio. El movimiento es decorativo, no representa el audio real, y se puede desactivar en Ajustes. El sistema no dibuja continuamente la escena en pausa o cuando la ventana está inactiva. Consulta [Brutalista](brutalista.md). También existen escenas de [Terminal](terminal.md), [Mixtape](mixtape.md) y [Vaporwave](vaporwave.md).

## Letras

El icono del reproductor muestra las letras disponibles de la pista. Para editar una letra o sincronizarla mediante marcas por línea o palabra, abre **Vista** en el panel de letras. Consulta la [guía detallada](lyrics.md).

Si quieres buscar en Internet, ve a **Ajustes → Letras**, activa la búsqueda en línea y usa la búsqueda individual o por lotes. Abrir la vista Letras por sí solo no consulta LRCLIB.

## Atajos de teclado

| Teclas | Acción |
| --- | --- |
| Espacio | Reproducir/pausar. |
| Ctrl + → / ← | Pista siguiente/anterior. |
| → / ← | Avanzar/retroceder 5 segundos. |
| Ctrl + ↑ / ↓ | Subir/bajar volumen. |
| S / R | Aleatorio/repetir. |
| ↑ / ↓ | Seleccionar pista en la lista. |
| Inicio / Fin | Primera/última pista. |
| Enter | Reproducir selección. |
| Ctrl + K | Buscar en la biblioteca. |
| E / L / C | Ecualizador/letras/cola. |
| ? | Abrir guía de atajos. |
| Esc | Quitar foco, limpiar búsqueda, cerrar un panel o regresar según la vista. |
| M / W | Marcar línea/palabra en el editor de sincronización con la pista en reproducción. |

Los atajos dependen del foco y de la página activa. Si estás escribiendo en un campo, sal de él antes de usar los controles generales. También están en **Ajustes → Atajos de teclado**.

## Actualizaciones y solución de problemas

| Situación | Qué revisar |
| --- | --- |
| No se ven canciones nuevas | Que la carpeta esté registrada y tenga archivos compatibles. Actualiza la biblioteca y consulta Diagnóstico. |
| El audio no suena | Selecciona **Salida compartida**, comprueba el dispositivo y volumen de Windows y vuelve a probar. |
| No se muestran letras | Comprueba si hay una letra local o activa una búsqueda explícita. No todas las pistas tienen coincidencia online. |
| No hay opción de instalar una actualización | Consulta **Ajustes → Actualizaciones**. Una copia portable o de desarrollo no admite la sustitución automática; instala Gio desde el release oficial. |
| El fondo no carga | Revisa formato, ruta local absoluta, tamaño y número de píxeles de la imagen. |
| Quiero cambiar de equipo | Cierra Gio, guarda una copia de todo su perfil y conserva tus carpetas musicales. Restaura solo con la aplicación cerrada y no sobrescribas una biblioteca que necesites conservar. |

El perfil actual y los perfiles de ediciones históricas son independientes. Consulta [instalación, datos y recuperación](install-update.md) antes de migrar o restaurar.
