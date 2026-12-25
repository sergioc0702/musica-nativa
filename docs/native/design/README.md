# Diseño de Música Nativa Gio

Este documento describe la interfaz vigente desde 1.2.0. Las 24 notas y planes intermedios del rediseño del 25 de diciembre de 2026 se conservan en el [historial del proyecto](https://github.com/sergioc0702/musica-nativa/tree/4498c02/docs); no son instrucciones para la interfaz actual.

- **Aurora escritorio:** paleta de referencia, degradados estáticos nativos, contornos suaves y colores del marco de Windows sincronizados con el tema. [Identidad visual y tokens](gio-aurora-escritorio.md).
- **Estructura:** barra lateral plegable, buscador superior, panel contextual y reproductor inferior fijo. Disposición adaptada a ventanas compactas sin duplicar los controles.
- **Inicio:** cabecera contextual con portada y título adaptable, accesos a biblioteca y mezcla, ranking, estantes de álbumes/artistas. La jerarquía visual y la distribución priorizan información útil.
- **Biblioteca:** tabla común de canciones con columnas alineadas; portadas, listas, artistas, favoritos y búsqueda reutilizan componentes. El panel contextual muestra metadatos de la pista, enlaces al artista y álbum, detalles del archivo y recomendaciones locales del artista.
- **Reproducción:** transporte, progreso, volumen y herramientas en la barra inferior. Letras, cola y ecualizador disponen de paneles flotantes y vistas completas; el panel contextual no repite sus controles.
- **Ajustes:** secciones responsivas, temas y fondos editables, biblioteca, salida WASAPI, diagnóstico, atajos y actualizador. Un aviso de actualización en la instalación remite a la vista de mantenimiento; nunca inicia la instalación sin confirmación.
- **Rendimiento:** carga de tres fuentes, caché acotada de carátulas, decodificación agrupada fuera de la interfaz, audio suspendido en reposo y repintados por eventos; sin animaciones permanentes ni WebView en Gio.

Los nombres y fronteras actuales de los módulos están en [arquitectura](../../architecture.md). Las mediciones, fixtures y límites se documentan en [rendimiento](../../performance/).
