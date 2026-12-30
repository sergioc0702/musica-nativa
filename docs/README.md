# Documentación de Música Nativa

Versión vigente: **1.3.0** (Windows x64). El [release oficial](https://github.com/sergioc0702/musica-nativa/releases/tag/v1.3.0) incluye el ejecutable y el instalador Gio y sus sumas SHA-256. El código de desarrollo posterior a 1.3.0 es exclusivamente nativo.

## Para usuarios

- [Primeros pasos y manual de uso](native/usage.md)
- [Instalación, actualización, migración y recuperación](native/install-update.md)
- [Letras, sincronización por línea/palabra y LRC](native/lyrics.md)
- [Diseño de la interfaz y tema Aurora escritorio](native/design/README.md)

## Para desarrolladores

- [Cómo leer el código paso a paso](leer-el-codigo.md)
- [Arquitectura del proyecto](architecture.md)
- [Frontend](../internal/frontend/README.md), [contrato](../internal/contract/README.md), [backend](../internal/backend/README.md) y [dominio](../internal/domain/README.md)
- [Desarrollo, pruebas, compilación y publicación](development.md)
- [Referencia de scripts Windows](../scripts/README.md)
- [Iconografía y regeneración de recursos](native/iconografia.md)
- [Parche local de malgo](../third_party/malgo/MUSICA-NATIVA.md)

## Rendimiento y verificación

- [Resumen y metodología de rendimiento](performance/README.md)
- [Verificación de la publicación y actualización 1.2.0](releases/verification-1.2.0.md)
- [Verificación de la publicación 1.3.0](releases/verification-1.3.0.md)
- [Notas de 1.3.0](releases/v1.3.0.md)
- [Notas de 1.2.0](releases/v1.2.0.md)

### Registro histórico

[Reorganización y pruebas del 26 de diciembre de 2026](history/reorganizacion-2026-12-26.md)

Las notas y mediciones anteriores no se reescriben como resultados de 1.2.0; describen su candidato, hardware y método originales.

| Versión | Notas |
| --- | --- |
| 1.3.0 | [Release](releases/v1.3.0.md) |
| 1.2.0 | [Release](releases/v1.2.0.md) |
| 1.1.0 | [Release](releases/v1.1.0.md) |
| 1.0.6 | [Release](releases/v1.0.6.md) |
| 1.0.5 | [Release](releases/v1.0.5.md) |
| 1.0.4 | [Release](releases/v1.0.4.md) |

## Licencias y avisos

- [Gio](performance/gio-LICENSE.txt)
- [Lucide](../internal/frontend/lucideicons/LICENSE), disponible también en el ejecutable Gio con `--icon-license`.
- [smtc-suite-go](LICENSE-smtc-suite-go.txt)
- [malgo/miniaudio](../third_party/malgo/LICENSE)
- [Archivos de audio de prueba](../internal/backend/audio/testdata/audio/NOTICE)

Las licencias de terceros no se modifican al actualizar la documentación.
