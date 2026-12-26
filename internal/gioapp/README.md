# Composición nativa Gio

El estado de UI pertenece únicamente a este paquete. Ningún módulo de datos,
audio ni tema puede importarlo.

| Área | Archivos de composición |
| --- | --- |
| Ciclo de vida y entrada | app*.go, bridge.go, core_contract.go, acciones y navegación |
| Marco principal | shell*.go, sidebar.go, header.go, caption*.go |
| Inicio y biblioteca | home*.go, library*.go, groups.go, track_table.go, playlists_view.go |
| Reproducción | player*.go, playback*.go, now_playing.go, related.go, queue*.go |
| Paneles y preferencias | floating.go, lyrics*.go, equalizer_view.go, settings_view.go, system_views.go |
| Sistema visual común | design.go, widgets.go, title_fit.go, geometry/ |
| Carátulas y actualizaciones | artwork_*.go, update_ui_windows.go |
| Adaptadores de tema | aurora.go, brutalista*.go, terminal*.go, mixtape*.go, vaporwave*.go |

geometry/ contiene cálculos compartidos independientes de Gio;
animation/ concentra la política de movimiento. La composición de vistas y
acciones permanece aquí; identidad, paletas, recetas de color y geometría de
cada familia viven en [themes](../themes/README.md). Los adaptadores conectan
ambas capas con los controles Gio.
El actualizador es [un paquete separado](../updater/).

Las vistas que necesitan el estado de UI no se convierten en subpaquetes
simplemente por contar archivos: primero se extrae un contrato de entrada
estable, luego se mueve una unidad coherente. No se permiten imports
circulares, duplicación del estado ni dependencia del motor sobre la UI.
