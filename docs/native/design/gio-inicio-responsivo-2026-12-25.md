# Corrección responsiva de Inicio Gio

- Se identificó un recorte vertical del título a dos líneas al expandir el menú; la geometría ahora reserva dos líneas completas con altura tipográfica explícita, sin solaparse con artista, álbum o acción.
- Hero compacto de 174 dp; si el panel derecho ya presenta la canción en reproducción, no se duplica la portada en el hero. Sin panel se mantiene una portada proporcionada.
- Duración y contadores alineados a la derecha, con espacio suficiente para la duración completa. En modo estrecho se mantienen los contadores en el encabezado.
- Tarjetas recientes con reproducción sobre la portada, título de dos líneas, metadatos de ancho completo y menor ocupación vertical. La acción de reproducir no abre la colección.
- Mixes de 64 dp de altura para recuperar espacio; se conserva el desplazamiento vertical.
- Pruebas geométricas con anchos de 330 a 1400 dp; clics reales para botones sobre la portada; fixture visual sintético de título largo con menú expandido, contraído y sin panel derecho en 1600×900 y 900×560. Suite go test -tags gio ./... y go vet -tags gio ./... correctas.
- Prueba de humo de 30 vistas y estados sobre biblioteca aislada de 240 canciones: sin errores. Mediana de primer cuadro 9.84 ms; es una sola ronda, no una comparación estadística de rendimiento.
- SHA-256 candidato: CAF7ADC96CE905CFC7A262FE49B577901345F106CF904635F80571A3E79F5913. No se modifica la instalación publicada.
