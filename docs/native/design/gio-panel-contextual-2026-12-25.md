# Panel lateral contextual
- Portada proporcionada (máximo 232 dp, adaptación por altura), encabezado Detalles con estado real (Sonando, En pausa, Seleccionada, En espera), título con altura real de texto y hasta dos líneas.
- Enlaces directos a artista y álbum con identidad correcta (incluidos álbumes homónimos), favoritos, encolar y añadir a playlist con etiquetas; accesos Letras/Cola juntos junto a las acciones, sin duplicar transporte ni volumen de la barra inferior.
- Próximas pistas interactivas: reproducción por índice sobre la instantánea de cola, con comprobación de orden antes de ejecutar. El índice real del servicio evita señalar erróneamente una ocurrencia duplicada. Estado vacío compacto y honesto.
- Validación: geometría de panel 210 dp a 334 dp en ventana amplia/compacta, estado de selección y reproducción, clic real de álbum homónimo y pista de cola, pruebas visuales sintéticas con reproducción/selección/cola vacía y títulos largos; go test -tags gio ./..., go vet -tags gio ./... y compilación superados.
- Sin nuevas dependencias, cachés ni temporizadores. SHA-256 candidato: F5FD3FC65EE14746450EABF69078D912A1937B4462A334EC671F04874C1A7771.
