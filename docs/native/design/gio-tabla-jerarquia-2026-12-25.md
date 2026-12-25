# Jerarquía visual de la tabla de canciones
- Encabezados y filas comparten geometría horizontal; numeración centrada, tiempos alineados al extremo derecho, columna de ordenación marcada con el acento Aurora y flecha de dirección.
- Superficie única, separadores discretos, selección neutral y canción actual con acento y estado de reproducción. Conserva el botón de favorito independiente y las acciones de ordenación.
- En ancho reducido conserva título y artista en dos líneas; la tabla compartida conserva comportamiento de Favoritos, listas, detalles y Cola.
- Pruebas: geometría 430–1400 dp, clic de encabezado y orden ascendente/descendente, clic de favorito, captura visual a 1600×900 y 900×560, con panel derecho/selección actual; go test -tags gio ./..., go vet -tags gio ./... y compilación superados.
- Sin nuevas dependencias, cachés o temporizadores. SHA-256: 0205FA007C9D0C69694DBA0B7F4EF71ABD6AAFE60705BC084B495ACAC035AE63.
