# Reorganización del 26 de diciembre de 2026

Registro histórico de las verificaciones y rutas de ese día. Consulta la [arquitectura vigente](../architecture.md) para localizar el código actual.

## Cierre de la reorganización local (26-12-2026)

- `store.go`: de 727 líneas no vacías a 30; 49 declaraciones distribuidas en ocho archivos por dominio. `libraryservice.go`: de 727 a 123 líneas no vacías, 57 declaraciones en siete archivos. `app.go`: de 753 a 311 líneas no vacías, 12 declaraciones en seis archivos; composición separada de navegación, entrada, sondeos y cachés. Se conservaron los cuerpos de las declaraciones, tipos, funciones públicas y campos JSON.
- Las pruebas puras de geometría y fuentes acompañan a sus respectivos paquetes. Una prueba de fronteras impide dependencias de geometría hacia UI o motor y de identidad hacia persistencia.
- `go test -tags gio ./...`, `go vet -tags gio ./...`, `go test ./...`, `go vet ./...`, grafo Gio sin Wails y compilación Windows correctos. Se generaron 272 capturas sintéticas de todas las familias; al comparar 156 capturas comunes con el candidato anterior, 145 fueron idénticas byte a byte; la diferencia máxima de las restantes fue 0,027 % de píxeles. Se comprobaron navegación y reproducción/pausa con audio silencioso en un perfil temporal.
- `bin/` conserva únicamente `musica-nativa-gio.exe` como ejecutable de desarrollo vigente. Se archivaron 17 compilaciones históricas (317,27 MiB, sin eliminarlas) bajo `bin/archive/`, con manifiesto SHA-256. No se reemplazó el instalador oficial ni se publicó un release.
- El ejecutable reorganizado abrió el perfil real con la paleta Menta y lila previa; 177 pistas, 77 portadas, 166 letras y 206 reproducciones conservadas, SQLite quick_check correcto antes y después. Se creó respaldo antes de sustituir la compilación local.

### Verificación de la segunda reorganización (26 dic 2026)

- Compilación y pruebas de Gio y Wails: correctas; go vet de ambas ediciones sin incidencias.
- 272 capturas sintéticas de regresión (1600×900 y 900×560): 247 idénticas byte a byte; la mayor variación de píxeles fue 0,40 %. No se cambió ningún algoritmo de los layouts.
- Prueba del ejecutable con una copia aislada de 12 WAV silenciosos: navegación por ocho vistas en las cinco familias, cuatro escenas y reproducción, pausa y cola correctas.
- Recorrido idéntico por las cinco familias antes y después: memoria privada reproduciendo 248,32 frente a 247,77 MiB; en pausa 248,36 frente a 247,77 MiB. CPU reproduciendo 6,24 frente a 5,62 % de un núcleo; en pausa 0,31 frente a 0 %. Muestras de cinco segundos, una ejecución por compilación; no representan una medición de batería ni una mejora estadísticamente demostrada. El recorrido acumula fuentes y recursos de cinco familias y no equivale al consumo de inicio con un solo tema.

La edición instalada y sus datos no se reemplazaron en esa prueba histórica. En el código actual solo queda main.go, con Gio. Las vistas con
receptor compartido permanecen en gioapp hasta una revisión de su contrato;
no se crean paquetes vacíos o wrappers que solo aparenten modularidad.

### Edición única Gio (desarrollo posterior a 1.3.0)

Se retiraron la segunda entrada, los bindings y frontend web, herramientas de
empaquetado y dependencias de la antigua edición. El actualizador conserva sus
nombres de activos y rutas de instalación para seguir aceptando actualizaciones
desde Gio 1.3.0. También se conserva la importación explícita del perfil
histórico, sin alterar sus datos.

Validación local: paquete nativo y manifiesto de dos ejecutables comprobados,
instalación/reinstalación/desinstalación aisladas, pruebas y go vet del proyecto,
modo de diagnóstico, 272 capturas sintéticas y ningún módulo ni import de
Wails en el grafo. No se publicó una versión nueva.
