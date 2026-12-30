package ui

import "musica-nativa/internal/frontend/session"

// Send reports backpressure on the UI thread. Callers that wait for a result
// must enter the pending state only after the command has been accepted.
func (u *State) Send(job session.Command) bool {
	if u.TrySend(job) {
		return true
	}
	u.Message = "Espera un momento"
	return false
}
