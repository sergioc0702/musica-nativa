# Panel Detalles sin controles duplicados
- Los paneles flotantes de Letras, Cola y Ecualizador de la barra inferior conservan sus funciones; se eliminan del lateral la vista previa de cola y sus accesos repetidos a Cola y Letras.
- Datos de la pista: título adaptable, portada, estado, enlaces a artista/álbum, formato, año y tamaño cuando el catálogo los proporciona. No se inventan datos ni se lee o decodifica audio adicional.
- Acciones contextuales: añadir a cola, añadir a playlist; favorito solo al inspeccionar una selección sin pista cargada (la barra inferior controla favorito de pista actual).
- Diseño comprobado a 1600×900 y 900×560, con reproducción y selección. Pruebas de geometría, metadatos y acción Encolar sin duplicados; go test -tags gio ./..., go vet -tags gio ./... y compilación correctos.
- SHA-256 candidato: 9B3EA9814CAA649A38FF7E0B7C3C2FDE26A8A8801764902A3C09404839C51599.
