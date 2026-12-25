# Rediseño Gio — etapa 3: reproductor

Barra inferior nativa en tres zonas, controles centrados, favoritos, reproducción, repetición, aleatorio, progreso con búsqueda al soltar, volumen/silencio y accesos de letras, cola y ecualizador. Tinte discreto derivado de 64 muestras de la portada ya decodificada; usa el mismo límite de caché, sin conservar imágenes adicionales. No se altera WASAPI ni la integración SMTC.

Pruebas de geometría y límites de búsqueda correctas; go test -tags gio ./..., go vet -tags gio ./... y compilación nativa correctos. Probe aislado de Windows: 14 vistas, reproducción, EQ, letras y regreso a Inicio correctos; DB original sin cambios. Interacción física de arrastre y revisión visual aún pendientes.