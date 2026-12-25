# Rediseño Gio - plan de continuidad

> Ejecutar cada etapa sobre la rama feat/gio-ui-redesign, con pruebas y commits pequeños.

**Objetivo:** recuperar la experiencia visual Wails sin reinstalar WebView2 y conservar consumo nativo.

**Arquitectura:** conservar Go, Gio, WASAPI, SQLite y SMTC. Centralizar el diseño en native_design.go, mantener estado de presentación en ui, usar listas virtuales y carátulas acotadas. El frontend Wails es referencia, no nuevo runtime.

## Etapas aprobadas

- [ ] 1. Sistema visual: verificar cambios de OpenCode, repetir comparación de CPU/RAM, revisar capturas y cerrar informe. Commit local.
- [ ] 2. Inicio: native_home.go, native_home_overview.go, native_home_overview_test.go y native_view.go. Modelo de estado cacheado por actualización de biblioteca/historial/fecha. Hero, mezclas, estantes, historial, artistas y redescubrimiento. Probar orden, faltantes, ancho mínimo, perfil aislado y rendimiento.
- [ ] 3. Reproductor: native_player_view.go y native_view.go. Layout adaptativo de tres zonas, controles, favorito, mute, progreso, letras, EQ y cola. Probar límites de ancho/tiempo, reproducción, atajos y consumo.
- [ ] 4. Navegación/paneles: native_shell.go, native_floating.go y handlers. Panel lateral y derecho alternables, ventanas internas con foco, arrastre, tamaño y Escape. Probar geometría, z-order, navegación, estados de editor y teclado.
- [ ] 5. Pulido: reutilizar diseños comunes en grupos, tabla, playlists, EQ, letras, temas y ajustes. Verificar pantallas, sin pérdida de funciones.
- [ ] Validación final: tests, vet, compilación, comparación reproducible y reporte. Sin push, release o cambios de instalación.

Riesgos: ventanas estrechas, fuentes/DPI, biblioteca vacía y pistas no disponibles, carátulas grandes, overlays que capturen input, edición de letras sin perder datos, cambios de tema y foco. Probar al menos 1600x900 y 900x560 con datos sintéticos. No afirmar paridad visual exacta si las capturas o pruebas no la demuestran.
