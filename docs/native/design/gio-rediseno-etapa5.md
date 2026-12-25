# Rediseño Gio — etapa 5 y validación del candidato

25 de diciembre de 2026. Rama local feat/gio-ui-redesign, base 4d06e58 (1.1.0). No se ha publicado, instalado ni modificado el perfil real.

## Cambios y alcance
- Rejilla virtualizada de álbumes y artistas con tarjetas adaptativas; portadas circulares para artistas, mosaicos de playlists, creación y confirmación de borrado conservadas.
- Tabla más limpia y menos operaciones de dibujo: se evita pintar una superficie detrás de una portada ya disponible y el separador individual de cada pista.
- Ajustes organizados por secciones, letras con mayor jerarquía y espacio para dos líneas, ecualizador gráfico de diez bandas en ventanas amplias y controles desplazables en tamaños pequeños.
- Inicio con degradado estático y mezcla aleatoria real. Los álbumes recientes se ordenan por modificación del archivo porque el esquema no almacena fecha de primera importación.
- Optimización de portada de reproducción: resolución 320 cuando el área física tiene hasta 320 px, 640 en pantallas de mayor densidad. Ambos tamaños comparten un solo espacio de caché; sin alterar el tamaño visual.
- Sin bibliotecas adicionales, WebView2 en la edición Gio, cambio del esquema SQLite, modificación funcional del motor WASAPI o SMTC.

## Verificaciones
- go test -tags gio ./... y go vet -tags gio ./... correctos; build-native.ps1 correcto.
- Pruebas específicas de modelos/identidad de álbum, rejillas, radios, contraste, geometría de paneles, z-order, arrastre y redimensionamiento con router Gio, búsqueda de reproducción al soltar (una sola orden) y límite de caché de carátulas.
- Probe real en Windows con copia del perfil de 240 WAV silenciosos/60 portadas: 14 vistas, reproducción, EQ, letras, regreso a Inicio, apertura de tres paneles, carga de letra local, cierre, menú lateral y panel derecho. SHA-256 del origen intacto.
- TestNativeVisualFixture: 42 renders PNG del dibujo real de Gio/D3D11 a 1600×900 y 900×560, con contenido sintético. Revisión visual de Inicio, canciones, tarjetas, EQ, letras, temas, ajustes y paneles. No son capturas del swapchain de la ventana real; la comprobación funcional usa el ejecutable real.

## Comparación de rendimiento
Mismo equipo y perfil sintético. Comparación inicial de tres pares alternados detectó reproducción con CPU mediana de 8,72 → 15,21 % de un núcleo, aunque el desplazamiento mejoró. Se introdujo la resolución acotada de portada y se repitieron dos pares base/nuevo/nuevo/base; 4 s Inicio y Lista, 12 s reproducción con WAV cortos, 24 desplazamientos. Valores medianos; CPU expresada respecto a un núcleo lógico, no porcentaje global. En el equipo hay 12 núcleos lógicos.

| Fase | RAM privada residente base → candidato (MiB) | Memoria comprometida base → candidato (MiB) | CPU base → candidato (% de núcleo) |
|---|---:|---:|---:|
| Inicio | 46,36 → 45,79 | 129,19 → 119,62 | 3,32 → 2,83 |
| Lista | 47,25 → 45,83 | 130,48 → 122,75 | 2,77 → 3,83 |
| Reproduccion | 53,43 → 52,47 | 138,82 → 132,62 | 13,65 → 9,78 |
| Desplazamiento | 62,26 → 58,68 | 153,85 → 149,41 | 45,37 → 33,60 |

- CPU de reproducción tras ajuste: 9,11 y 10,44 % de núcleo; base 10,19 y 17,11. Mediana más baja en esta repetición; variabilidad entre ensayos impide atribuir toda la mejora exclusivamente a la portada.
- Desplazamiento mejora en la mediana de la repetición. En Lista sin reproducción sube la CPU absoluta por aproximadamente un punto de un núcleo, con RAM privada y memoria comprometida menores.
- Los WAV cortos cambian pistas rápidamente; no representan toda una sesión real. No se midió FPS ni GPU, ni se garantiza rendimiento idéntico en cada equipo, perfil o tema. Conviene prueba larga con biblioteca real antes de publicar.
- SHA-256 candidato final: F49AD2AB8C171F5432B23475A26569B321A0E925A9AF8078183706210972AF61. Base: 6BB853443D7DFFB5DC81B45DC6BCD98103471B61610D7449BC63594362699210. Fuente de fixture: 5BD9DF6B9B689D394C3CD67D1AD7277B8F3D8658063E6A7FF35A271D0A5D0A76.

Evidencia: suite-summary.json de comparación inicial y optimizada, registros de probe y renders generados localmente. No se versionan perfiles, ejecutables ni PNG.