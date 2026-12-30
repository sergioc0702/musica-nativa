package queue

import (
	"fmt"
	"slices"
)

// Edit validates the displayed order before applying a row action.
func (q *Queue) Edit(expected []string, row int, action string) error {
	if !q.Matches(expected) || row < 0 || row >= len(q.ids) {
		return fmt.Errorf("La cola cambió. Selecciona la pista de nuevo.")
	}
	if q.mode.Shuffle {
		return fmt.Errorf("Desactiva el modo aleatorio antes de editar el orden.")
	}
	switch action {
	case "up", "down":
		other := row - 1
		if action == "down" {
			other = row + 1
		}
		if other < 0 || other >= len(q.ids) {
			return nil
		}
		q.ids[row], q.ids[other] = q.ids[other], q.ids[row]
		if q.at == row {
			q.at = other
		} else if q.at == other {
			q.at = row
		}
	case "remove":
		if row == q.at {
			return fmt.Errorf("No quites la pista actual; cambia a otra primero.")
		}
		q.ids = slices.Delete(q.ids, row, row+1)
		if q.at < 0 && row < q.gap {
			q.gap--
		}
		if row < q.at {
			q.at--
		}
	default:
		return fmt.Errorf("Acción desconocida")
	}
	q.ordered = slices.Clone(q.ids)
	return nil
}
