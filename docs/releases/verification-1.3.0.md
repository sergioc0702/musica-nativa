# Verificación de la release 1.3.0

- [Release pública v1.3.0](https://github.com/sergioc0702/musica-nativa/releases/tag/v1.3.0), estable, seis activos.
- [GitHub Actions: Windows amd64, Gio y Wails](https://github.com/sergioc0702/musica-nativa/actions/runs/51906444166), concluido satisfactoriamente.
- Tag: 11e84f01d0b90653bcfea49f472db72b16d5a32f.
- Versión PE de Gio: 1.3.0.0.

## Activos descargados y comprobados

| Archivo | Bytes | SHA-256 verificado |
| --- | ---: | --- |
| musica-nativa-gio-windows-amd64.exe | 20001792 | 0f0eb1d654a9cb04d75f9dc5fc9dd2456263c4ec6b04f19525e7fbed7bab99a6 |
| Musica-Nativa-Gio-Setup-v1.3.0.exe | 6914048 | 199830809b39e2cb0e8140b2a207d1228b245dbcea393fbb5ff73efb2ca670a8 |
| musica-nativa-windows-amd64.exe | 17947136 | 155c3aca4e6003f733628201c4e8f2b316cc63828e7c16ee0bee5b3f9f7105fb |
| Musica-Nativa-Setup-v1.3.0.exe | 7958528 | 706873a77ec9a09f3a836ee1042085397957190c65b70d361ac2835dceb9 |

Los manifiestos SHA256SUMS y SHA256SUMS-GIO también se descargaron; las cuatro sumas coincidieron exactamente. Comprobación efectuada el 26 de diciembre de 2026.

## Actualización

Antes de publicar: actualización real aislada del binario 1.2.0 al candidato local 1.3.0; primer frame saludable, hash del ejecutable instalado correcto, ejecutable anterior preservado y snapshot SQLite íntegro. El perfil sintético conservó 12 pistas, 12 imágenes y 12 reproducciones. Se aprobó la comprobación de metadatos de instalación y la suite de actualización/rollback.

La edición instalada del usuario no se actualizó durante estas pruebas. La notificación de icono al Shell y la sincronización del registro se ejecutan al confirmar el arranque de una actualización válida. La caché que conserve Windows en un anclaje concreto deberá verificarse después de actualizar en su equipo.
