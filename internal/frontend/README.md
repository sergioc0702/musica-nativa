# Frontend de escritorio

[app.go](app.go) expone la entrada a la aplicación y los créditos de los recursos. [window/run.go](window/run.go) abre la ventana y conecta la sesión con la interfaz. Cada ventana tiene un [ui.State](ui/state.go) y un [session.Bridge](session/bridge.go).

## Recorrido de una acción

1. Una vista de [library](library/) o el [teclado](window/input.go) llama a [commands.Play](commands/player.go) con la fila elegida.
2. [State.Send](ui/commands.go) solicita un lugar en la cola mediante [Bridge.TrySend](session/bridge.go). El trabajador ejecuta `PlaySelection` a través de [contract.Service](../contract/service.go).
3. El backend avisa de los cambios mediante `contract.Events`. [window/events.go](window/events.go) incorpora los resultados pendientes. Si una lista o letra ya cambió de selección, descarta la respuesta antigua.
4. [window/frame.go](window/frame.go) consulta la reproducción y elige las vistas para el siguiente cuadro.

Cuando la cola está llena, `State.Send` avisa al usuario y devuelve `false`. La vista debe esperar a que la orden sea aceptada antes de borrar un borrador, cambiar la selección o mostrar una espera. El [panel flotante](player/floating.go) usa `TrySend` directamente para reintentar en el siguiente cuadro. Las [pruebas de letras](integration/lyrics_handlers_test.go) y de [listas y cola](commands/queue_test.go) cubren el rechazo y el reintento.

## Dónde trabajar

| Carpeta | Responsabilidad |
| --- | --- |
| [window](window/) | Eventos de Gio, teclado, cabecera, barra lateral y composición de pantallas. |
| [session](session/) | Canales de comunicación, órdenes, notificaciones y carga de carátulas. |
| [commands](commands/) | Acciones de biblioteca, listas, cola, reproducción y deslizadores que comparten varias vistas. |
| [ui](ui/) | [Estado](ui/state.go), [inicialización](ui/setup.go), navegación, caché, botones y texto compartidos. |
| [library](library/) | Inicio, grupos de álbumes y artistas, listas y tabla de pistas. |
| [player](player/) | Barra de reproducción, cola, ecualizador, recomendaciones y paneles flotantes. |
| [lyrics](lyrics/) | Lectura, preferencias, edición y sincronización de letras. |
| [settings](settings/) y [updates](updates/) | Ajustes, diagnóstico y pantalla de actualizaciones. El estado de la comprobación se mantiene en `updates`. |
| [appearance](appearance/) y [palette](palette/) | Selección y edición de temas, vista previa y cálculo de colores. |
| [scenes](scenes/) y [themes](themes/) | Composiciones por familia visual y sus fuentes, iconos y componentes gráficos. |
| [geometry](geometry/) y [animation](animation/) | Cálculos de posición y reglas de movimiento. |
| [platform](platform/) y [lucideicons](lucideicons/) | Integración con Windows y recursos de iconografía. |
| [integration](integration/) | Pruebas que combinan varias áreas o usan el servicio real con un perfil temporal. |

Mantén el dibujo propio de cada pantalla junto a su funcionalidad. Reserva `ui` para piezas reutilizables y el estado de la ventana. Las vistas de producción usan el [contrato](../contract/README.md) para comunicarse con el [backend](../backend/README.md).

## Pruebas

Ejecuta `go test ./internal/frontend/...` desde la raíz o limita las pruebas a una carpeta, por ejemplo `go test ./internal/frontend/player`. La [guía de desarrollo](../../docs/development.md) explica cómo generar capturas de todas las familias con una biblioteca sintética.
