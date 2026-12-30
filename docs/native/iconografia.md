# Identidad compartida con Mi Música Android

## Origen y decisiones
- Logotipo original: repositorio del usuario sergioc0702/AUDIO-LABEL-MUSIC, rama main, android/app/src/main/res/mipmap-xxxhdpi/ic_launcher.png (blob 682df61d99458216554944c71859ab7b22cc53e6). Copia exacta 192x192, SHA256 34626F7F54E28A788DE60A86679A07A647522202396E2D2E01EC00768891133D.
- cmd/appicon genera el PNG de 512 px y un ICO multirresolución (16–256 px) desde esa fuente. No se redibuja el logo. Se utiliza en la barra lateral y en el recurso de la aplicación, incluido el HWND real de Gio; los iconos del sistema y los accesos directos usan el recurso del nuevo ejecutable.
- La app Android utiliza lucide-react-native 1.69.0. El catálogo de escritorio incluye 48 símbolos equivalentes de lucide-static 1.69.0, con variantes rellenas de play, pause y corazón, convertidos de los contornos tipográficos originales a IconVG vectorial. Los colores de controles siguen los temas; no se añade una dependencia JavaScript ni un motor SVG.
- La licencia ISC/MIT completa está en internal/frontend/lucideicons/LICENSE y embebida en el ejecutable, consultable con --icon-license.

## Regeneración
Descargar el paquete npm fijado lucide-static@1.69.0 en un directorio temporal y extraer package/font/lucide.ttf y package/font/codepoints.json.
Ejecutar desde la raíz:

    go run ./cmd/lucidegen -font <lucide.ttf> -codepoints <codepoints.json>
    go run ./cmd/appicon

La compilación normal utiliza los recursos ya generados y no requiere npm.

## Verificación del candidato del 25 de diciembre
- Rasterización de los 48 vectores a partir de IconVG y diferenciación de favorito relleno/contorno comprobadas.
- Render visual de 1600x900 y 900x560, todas las vistas del fixture sintético.
- go test -tags gio ./..., go vet -tags gio ./... y scripts/build-native.ps1 pasaron.
- Prueba funcional de navegación, reproducción, paneles flotantes y cambio de temas en perfil separado. Captura de la ventana real muestra el logotipo en el título junto al texto y en la barra lateral; se conserva el marco Aurora.
- El ejecutable devuelve los textos ISC/MIT con --icon-license. SHA256 del candidato de aquella prueba: A6BC16B81356CCB84A8E494024327A4660F439F6823BC09BC14BD59186DC948A.

Durante la prueba del candidato no se modificó la instalación personal de Windows. La versión 1.2.0 publicada conserva la misma fuente gráfica, el catálogo de 48 iconos y el recurso Windows de marca. La actualización real presentó el icono nuevo en la ventana y se documenta en [verificación 1.2.0](../releases/verification-1.2.0.md). No se modificó la aplicación Android.