# Ajustes Gio: rediseño de la pantalla principal

- Seis secciones funcionales: Aplicación, Apariencia, Biblioteca, Sistema, Reproducción y Dispositivo de salida.
- Una columna por debajo de 880 dp de contenido y dos columnas a partir de ese ancho; ancho máximo de 1240 dp, tarjetas agrupadas, separadores discretos, jerarquía de texto y filas completas activables por clic o teclado.
- Se conserva la paleta del tema activo, los iconos Lucide y las acciones; las opciones de selección de tema se concentran en su galería existente (no se eliminó ningún tema).
- Los estados de actualización, ecualizador, salida activa y dispositivo son reales; no se hacen comprobaciones remotas al entrar en Ajustes.
- No se agregan dependencias, temporizadores, desenfoques ni cachés adicionales.
- Validación: test de agrupaciones responsivas y acciones preservadas, test de geometría, suite go test -tags gio ./..., go vet -tags gio ./..., fixture visual 1600×900 y 900×560, 18 recorridos reales mediante Clickable sin estancamiento.
- SHA-256 del ejecutable candidato: 66C89ACD39FB3237B4449675D7A1CB72B4AAEB318D15E064C51AAEB16F8F8A81.
