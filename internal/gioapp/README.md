# Composición nativa Gio

El estado de UI pertenece únicamente a este paquete. Ningún módulo de datos,
audio ni tema puede importarlo.

| Área | Archivos de composición |
| --- | --- |
| Ciclo de vida | app.go, app_input.go, app_navigation.go, app_probe.go, bridge.go, core_contract.go |
| Navegación y ventana | shell.go, shell_view.go, sidebar.go, header.go, caption*.go |
| Biblioteca | home*.go, library*.go, groups.go, track_table.go, playlists_view.go |
| Reproducción | player*.go, playback*.go, now_playing.go, related.go, queue*.go |
| Paneles | floating.go, lyrics*.go, equalizer_view.go |
| Preferencias | settings_view.go, system_views.go, theme*.go |
| Componentes | design.go, widgets.go, title_fit.go |
| Carátulas | artwork_cache.go, artwork_loader.go |
| Temas | aurora.go, brutalista*.go, terminal*.go, mixtape*.go, vaporwave*.go |
| Actualizaciones | update_ui_windows.go |

geometry/ contiene cálculos compartidos independientes de Gio;
animation/ concentra la política de movimiento. La identidad, paletas
y geometría específica se buscan en [themes](../themes/README.md).
El actualizador es [un paquete separado](../updater/).

Las vistas que necesitan el estado de UI no se convierten en subpaquetes
simplemente por contar archivos: primero se extrae un contrato de entrada
estable, luego se mueve una unidad coherente. No se permiten imports
circulares, duplicación del estado ni dependencia del motor sobre la UI.
