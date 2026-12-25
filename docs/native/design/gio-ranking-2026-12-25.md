# Jerarquía visual del ranking de Inicio

- Contenedor único de Aurora con separadores discretos; posición, portada, título, artista y duración alineados. Sin columnas o nuevos datos adicionales.
- Resaltado ligero de la pista actual, compatible con tema activo; los mismos IDs de botones y cola de reproducción se conservan.
- Geometría verificada de 280 a 1400 dp, clic real sobre ranking, prueba visual sintética de cinco filas a 1600×900 y 900×560; go test -tags gio ./..., go vet -tags gio ./... y compilación aprobados.
- Sin dependencias, capas pesadas ni temporizadores nuevos. SHA-256 candidato: 1DF33E78FC6D6E94CFBAFD236AF33223136C488E156EE77D29403D9268EFBE45.
