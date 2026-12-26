package artwork

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"strings"
	"testing"
)

func TestURLAndFromDataURL(t *testing.T) {
	if got := URL(""); got != "" {
		t.Fatalf("URL de id vacío = %q; se esperaba vacío", got)
	}
	if got := URL("cover-id"); got != PathPrefix+"cover-id" {
		t.Fatalf("URL = %q; se esperaba %q", got, PathPrefix+"cover-id")
	}

	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	data := encoded.Bytes()
	value := "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
	got, err := FromDataURL(value)
	if err != nil {
		t.Fatalf("FromDataURL rechazó una imagen PNG: %v", err)
	}
	if got.MIME != "image/png" || len(got.ID) != 64 || !bytes.Equal(got.Data, data) {
		t.Fatalf("imagen decodificada inesperada: MIME=%q id=%q bytes=%v", got.MIME, got.ID, got.Data)
	}
}

func TestFromDataURLRejectsInvalidInput(t *testing.T) {
	for _, value := range []string{"", "data:image/png,abc", "data:image/png;base64,%%%", "data:image/gif;base64," + base64.StdEncoding.EncodeToString([]byte("gif"))} {
		t.Run(strings.ReplaceAll(value, "/", "_"), func(t *testing.T) {
			if _, err := FromDataURL(value); err == nil {
				t.Fatal("FromDataURL aceptó una imagen inválida")
			}
		})
	}
}
