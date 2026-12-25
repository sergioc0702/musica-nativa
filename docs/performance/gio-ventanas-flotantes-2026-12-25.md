# Pulido visual de ventanas flotantes
- Cabeceras unificadas (Ampliar y Cerrar), zonas de arrastre/redimensionamiento separadas y paleta Aurora conservada.
- Letras: resumen de pista compacto; líneas de texto normales se ajustan al ancho y altura real sin límite artificial de dos líneas. Se conserva el comportamiento de sincronización por palabra y el desplazamiento de la línea activa.
- Cola: numeración, carátulas, títulos, artistas y duración alineada; la pista activa se identifica por índice de reproducción real. Acción de reproducir conserva el orden de cola.
- Ecualizador: diez bandas visibles en ventana estándar de 440×430 dp, ganancias alineadas, preajustes en dos columnas, controles existentes preservados.
- Pruebas: geometría de 340×260 a 720×620, migración de línea larga sintética, arrastre y redimensionamiento, capturas de cada ventana individual y juntas a 1600×900 y 900×560. Go test -tags gio ./..., go vet -tags gio ./..., compilación y prueba de humo de 30 vistas y estados (incluidos los tres paneles) superadas.
- Sin temporizadores ni nuevas dependencias. SHA-256: A0614208C7BB730665CD8ED466DB222793099122BB930D95CD8EB339583925E3.
