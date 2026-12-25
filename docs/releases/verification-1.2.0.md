# Verificación de la release 1.2.0

**Resultado: publicación estable y actualización real de Gio aprobadas el 25 de diciembre de 2026.**

| Evidencia | Resultado |
| --- | --- |
| [Release v1.2.0](https://github.com/sergioc0702/musica-nativa/releases/tag/v1.2.0) | Pública, estable, seis activos publicados. |
| [Commit etiquetado](https://github.com/sergioc0702/musica-nativa/commit/e532df2909133a2b11c0208a7c422659f495fff8) | `e532df2909133a2b11c0208a7c422659f495fff8` |
| [GitHub Actions](https://github.com/sergioc0702/musica-nativa/actions/runs/51862944503) | Ejecución completada, éxito. |
| Versión PE Gio | 1.2.0.0 |
| Verificación posterior | Los seis archivos se descargaron desde la release; sus tamaños coinciden y los cuatro binarios pasaron SHA-256. |

## Sumas SHA-256 verificadas

| Activo | Bytes | SHA-256 |
| --- | ---: | --- |
| musica-nativa-gio-windows-amd64.exe | 18.234.368 | `012781ca259c1d2d4c7cfe3d86945c1eb620be0a35a747bd2ce657a23f7c9aa0` |
| Musica-Nativa-Gio-Setup-v1.2.0.exe | 6.365.184 | `a7f22384b046db9e49717ee1e46a7fb6a8464c57159841634503a1dff755d9b9` |
| musica-nativa-windows-amd64.exe | 17.888.768 | `619038460a1fd691a02a33834ea6af15fef4e9af3423261e51c374a376a27745` |
| Musica-Nativa-Setup-v1.2.0.exe | 7.946.240 | `d844ccf592ab468f81aeeb636bfb83a02517841ef29e99b0cc7be60be5a25956` |

Los manifiestos son `SHA256SUMS-GIO` (205 bytes) y `SHA256SUMS` (197 bytes). Descargar desde GitHub y comprobar las sumas permite verificar la integridad, no una identidad criptográfica de editor. Los ejecutables no tienen firma Authenticode. Los hashes de compilaciones locales y candidatos anteriores son diferentes, aun cuando incluyan el mismo código.

## Pruebas de CI y locales

- Compilación/empaquetado Wails, pruebas Go y 59 pruebas de frontend correctas.
- Prueba del parche de malgo contra bloqueo durante la enumeración de dispositivos.
- Compilación y pruebas de Gio en Windows amd64 sin Wails/WebView2; Go vet y prueba de instalación aislada, reinstalación y desinstalación aprobadas.
- Preparación, comprobación y publicación de los seis activos desde el flujo oficial.
- Pruebas del nuevo aviso de actualización: consulta inicial exclusiva de una instalación válida y sin concurrencia duplicada; clic del aviso dirige a la pantalla de Actualizaciones sin instalar nada.
- En el candidato previo a la publicación se ejecutaron 30 vistas y 116 capturas sintéticas. Las pruebas de audio y SMTC con WAV silenciosos verificaron reproducción, pausa, pista anterior/siguiente y recuperación de la sesión. Consulta [rendimiento](../performance/README.md) para las cifras de los candidatos.

## Actualización real

En una instalación de Windows 11 que ya tenía la edición Gio:

1. Se comprobó primero el paso desde el candidato instalado 1.0.6 hasta el binario oficial 1.1.0; su hash coincidió con el manifiesto público.
2. Desde Ajustes de 1.1.0, la aplicación detectó la oferta estable **Gio v1.2.0 disponible** tras publicarse el release.
3. Se utilizó la acción de descarga, instalación y reinicio integrada, sin reinstalar manualmente ni importar de nuevo el perfil.
4. La aplicación nueva respondió correctamente; la versión PE era 1.2.0.0 y el hash del ejecutable instalado coincidió con el activo publicado.
5. Se verificó que los respaldos de ambos reemplazos contenían el ejecutable anterior y una instantánea SQLite. Los conteos de canciones, letras, playlists y escuchas antes y después del último cambio fueron idénticos; la comprobación `PRAGMA quick_check` devolvió `ok` para el respaldo y el perfil vigente.
6. Al abrir Ajustes → Actualizaciones en la instancia reiniciada, sin ejecutar una búsqueda manual, mostraba **Gio 1.2.0 · Al día** y la fecha/hora del chequeo inicial. Se verificó así la consulta automática de arranque de la release instalada.

No se incluyeron archivos de la biblioteca personal ni capturas de sus contenidos en el repositorio. Este recorrido real valida la actualización en ese entorno; no certifica todos los controladores, equipos, escenarios de fallo, accesibilidad, consumo eléctrico ni una primera instalación en un Windows recién instalado. Los escenarios de error del helper se mantienen cubiertos con pruebas aisladas y transporte simulado.

No hizo falta modificar los tags anteriores ni reconstruir una release publicada después de las pruebas.
