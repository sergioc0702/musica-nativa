# Temas nativos

Cada familia es una unidad extensible. IDs, nombres y colores persistidos
viven en `palettes.go`; los colores propios del material visual se ubican
en `skin.go` cuando existen. Las fuentes y sus licencias están junto a su
identidad en `gio/fonts/`. Las familias no importan el motor ni el estado
mutable de la UI.

| Familia | Carpeta | Recursos |
| --- | --- | --- |
| Estándar | [standard](standard/) | Cuatro paletas, tipografía Go y Lucide |
| Brutalista | [brutalista](brutalista/) | Seis paletas, Material, Anton y Archivo |
| Terminal | [terminal](terminal/) | Seis paletas, iconos de píxel, JetBrains Mono |
| Mixtape | [mixtape](mixtape/) | Seis paletas, carcasa de casete, Bricolage/Reenie |
| Vaporwave | [vaporwave](vaporwave/) | Seis paletas, neón, Space Grotesk/VT323 |

`family/` guarda IDs persistentes; `catalog/` agrega paletas; `identity/`
resuelve la identidad por familia y `visual/` define su contrato de Gio.
Los cálculos exclusivos de la disposición viven en `<familia>/gio/layout.go`,
y la UI compone esos resultados sin duplicar estado, controles o acciones.

Para añadir una familia: crear un paquete de datos sin dependencias de UI,
darle un ID estable, agregar las paletas al catálogo, incorporar identidad
Gio con sus licencias y geometría y registrar las vistas correspondientes.
Añadir pruebas de catálogo, geometría adaptable, fuentes, estado de reposo
y capturas visuales. No introducir timers permanentes ni cachés sin límite.
