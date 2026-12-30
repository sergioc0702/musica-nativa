package lyrics

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const MaxExportBytes = 2 << 20

func ValidateExport(text string) error {
	if len(text) > MaxExportBytes || !utf8.ValidString(text) {
		return fmt.Errorf("el archivo LRC no es válido o supera 2 MB")
	}
	lines, synced := Parse(text)
	if !synced {
		return fmt.Errorf("la letra no tiene tiempos: sincronízala antes de exportar")
	}
	for _, line := range lines {
		if strings.TrimSpace(line.Text) != "" {
			return nil
		}
	}
	return fmt.Errorf("la letra sincronizada no contiene texto")
}
