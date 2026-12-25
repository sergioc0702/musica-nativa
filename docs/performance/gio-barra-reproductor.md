# Barra de reproducción adaptable

## Diseño
- A partir de 1200 dp, una fila horizontal de 78 dp: portada, metadatos y favorito; transporte; tiempo y avance; herramientas; volumen con porcentaje.
- Por debajo de 1200 dp, dos filas de 94 dp; la portada mantiene su propia zona. Se conserva el comportamiento de los controles y se desactiva la interacción de avance sin una canción.
- La geometría se define por separado; el marco y la altura del contenido comparten el cálculo. No se añaden dependencias ni procesos.

## Verificación local (2026-12-25)
- Pruebas de geometría en 900–2560 dp, sin solapamientos; versiones de 1600x900 y 900x560 renderizadas en el fixture visual con Aurora.
- go test -tags gio ./..., go vet -tags gio ./... y scripts/build-native.ps1 correctos.
- Sonda funcional en perfil sintético: navegación, reproducción, cambio/restauración de temas y paneles flotantes correctos; base de datos original del fixture intacta.
- SHA256 del candidato: C26E44713A7B77E624CAB479069DA6ED710B59B4E4BA0C09ED67331C2C774505.

## Medición exploratoria
Mismo perfil de 240 WAV silenciosos con Aurora, una ejecución por versión. RAM privada residente (MiB) y CPU porcentual de un núcleo lógico:

| Fase | RAM anterior | RAM candidata | CPU anterior | CPU candidata |
|---|---:|---:|---:|---:|
| Inicio | 95.46 | 54.92 | 2.58 | 2.05 |
| Lista | 97.63 | 56.40 | 2.06 | 1.03 |
| Reproducción | 97.89 | 52.88 | 17.22 | 4.60 |
| Desplazamiento | 98.68 | 60.65 | 44.62 | 28.08 |

Memoria comprometida durante reproducción: 162.46 a 148.11 MiB. Una pareja de ejecuciones con arranque inicial más lento no prueba una mejora causal ni representa una garantía de consumo. No se observa regresión en esta prueba.