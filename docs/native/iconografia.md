# Identidad compartida con Mi Música Android

## Origen y decisiones
- Logotipo original: repositorio del usuario sergioc0702/AUDIO-LABEL-MUSIC, rama main, android/app/src/main/res/mipmap-xxxhdpi/ic_launcher.png (blob 682df61d99458216554944c71859ab7b22cc53e6). Copia exacta 192x192, SHA256 34626F7F54E28A788DE60A86679A07A647522202396E2D2E01EC00768891133D.
- La barra lateral usa [el original integrado en la aplicación](../../internal/branding/android-launcher.png). Windows, la ventana de Gio y los accesos directos usan el [ICO multirresolución](../../build/windows/icon.ico) de 16 a 256 px. El [generador](../../cmd/appicon/main.go) también escribe una copia de 512 px en `build/appicon.png` para uso local. Git ignora ese PNG y la compilación no lo necesita.
- La app Android utiliza lucide-react-native 1.69.0. El catálogo de escritorio incluye 48 símbolos equivalentes de lucide-static 1.69.0, con variantes rellenas de play, pause y corazón, convertidos de los contornos tipográficos originales a IconVG vectorial. Los colores de controles siguen los temas; no se añade una dependencia JavaScript ni un motor SVG.
- La licencia ISC/MIT completa está en internal/frontend/lucideicons/LICENSE y embebida en el ejecutable, consultable con --icon-license.

## Regeneración
Para regenerar los iconos, extrae `package/font/lucide.ttf` y `package/font/codepoints.json` del paquete `lucide-static@1.69.0` en un directorio temporal. Ejecuta estos comandos desde la raíz con las rutas de los archivos extraídos.

    go run ./cmd/lucidegen -font <lucide.ttf> -codepoints <codepoints.json>
    go run ./cmd/appicon
    go test ./cmd/lucidegen ./internal/frontend/lucideicons

[lucidegen](../../cmd/lucidegen/main.go) genera los 48 vectores en [icons_gen.go](../../internal/frontend/lucideicons/icons_gen.go) y el índice que recorre la prueba de rasterización en [icons_gen_test.go](../../internal/frontend/lucideicons/icons_gen_test.go). Ambos archivos se versionan juntos. La compilación normal usa los vectores ya generados y prescinde de npm y del índice de pruebas.

## Verificación del candidato del 25 de diciembre
- Rasterización de los 48 vectores a partir de IconVG y diferenciación de favorito relleno/contorno comprobadas.
- Render visual de 1600x900 y 900x560, todas las vistas del fixture sintético.
- go test -tags gio ./..., go vet -tags gio ./... y scripts/build-native.ps1 pasaron.
- Prueba funcional de navegación, reproducción, paneles flotantes y cambio de temas en perfil separado. Captura de la ventana real muestra el logotipo en el título junto al texto y en la barra lateral; se conserva el marco Aurora.
- El ejecutable devuelve los textos ISC/MIT con --icon-license. SHA256 del candidato de aquella prueba: A6BC16B81356CCB84A8E494024327A4660F439F6823BC09BC14BD59186DC948A.

Durante la prueba del candidato no se modificó la instalación personal de Windows. La versión 1.2.0 publicada conserva la misma fuente gráfica, el catálogo de 48 iconos y el recurso Windows de marca. La actualización real presentó el icono nuevo en la ventana y se documenta en [verificación 1.2.0](../releases/verification-1.2.0.md). No se modificó la aplicación Android.
