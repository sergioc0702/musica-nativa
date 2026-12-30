package themes

import (
	"encoding/hex"
	"fmt"
	"strings"
	"unicode/utf8"
)

// ValidateDraft normalizes a user theme before preview or persistence.
func ValidateDraft(t Theme) (Theme, error) {
	if t.BuiltIn {
		return Theme{}, fmt.Errorf("los temas incluidos no se pueden sobrescribir")
	}
	t.Name = strings.TrimSpace(t.Name)
	if t.Name == "" || utf8.RuneCountInString(t.Name) > 32 {
		return Theme{}, fmt.Errorf("escribe un nombre de 1 a 32 caracteres")
	}
	for _, c := range []*string{&t.Background, &t.Accent, &t.Surface, &t.Text, &t.Muted} {
		v := strings.ToLower(strings.TrimSpace(*c))
		if len(v) != 7 || v[0] != '#' {
			return Theme{}, fmt.Errorf("usa colores de seis dígitos, por ejemplo #121214")
		}
		if _, err := hex.DecodeString(v[1:]); err != nil {
			return Theme{}, fmt.Errorf("color no válido: %s", v)
		}
		*c = v
	}
	return t, nil
}
