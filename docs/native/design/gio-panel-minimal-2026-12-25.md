# Simplificación del panel contextual
- Estado como texto, portada central y una sola fila de cuatro iconos sin mosaicos individuales (favorito, añadir a cola, playlist y letras). Los nombres aparecen al interactuar; accesibilidad semántica preservada.
- Cola con máximo tres pistas visibles, sin caja adicional; enlace discreto Ver cola, pistas seleccionables y estado vacío de una línea.
- Se preservan enlaces de álbum/artista y las acciones sin duplicar transporte inferior.
- Geometría adaptativa, clics de álbum y cola, pruebas de máximo de tres pistas y cuatro acciones, fixture visual 1600×900 y 900×560, go test -tags gio ./..., go vet -tags gio ./... y compilación superados.
- SHA-256: 96B7ADDA845C4E408C48C1B8CCCD7E7514C4ACF5BD252D1B0BCBC5A713C3245F. Sin nuevas dependencias ni temporizadores.
