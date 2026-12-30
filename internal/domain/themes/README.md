# Temas nativos

[El catálogo](catalog/) conserva identificadores y paletas. Los recursos específicos de Gio viven en [frontend/themes](../../frontend/themes/). Cada familia tiene sus propias fuentes, licencias y cálculos de geometría.

| Familia | Carpeta | Recursos |
| --- | --- | --- |
| Estándar | [standard](standard/) | Cuatro paletas, tipografía Go y Lucide |
| Brutalista | [brutalista](brutalista/) | Seis paletas, Material, Anton y Archivo |
| Terminal | [terminal](terminal/) | Seis paletas, iconos de píxel, JetBrains Mono |
| Mixtape | [mixtape](mixtape/) | Seis paletas, carcasa de casete, Bricolage/Reenie |
| Vaporwave | [vaporwave](vaporwave/) | Seis paletas, neón, Space Grotesk/VT323 |

[family](family/) guarda los identificadores persistentes. [identity](../../frontend/themes/identity/) resuelve las fuentes y los iconos para cada familia. [visual](../../frontend/themes/visual/) define el contrato gráfico compartido.

Para añadir una familia, crear un paquete de datos sin dependencias de UI,
darle un ID estable, agregar las paletas al catálogo, incorporar identidad
Gio con sus licencias y geometría y registrar las vistas correspondientes.
Añadir pruebas de catálogo, geometría adaptable, fuentes, estado de reposo
y capturas visuales. No introducir timers permanentes ni cachés sin límite.
