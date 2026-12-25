package core

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"

	"musica-nativa/internal/library"
)

func TestArtworkThumbnailRouteResizesAndCaches(t *testing.T) {
	store := openTestStore(t)
	source := image.NewRGBA(image.Rect(0, 0, 1024, 768))
	source.Set(0, 0, color.RGBA{R: 220, G: 90, B: 60, A: 255})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatal(err)
	}
	art, ok := library.NewArtwork(encoded.Bytes())
	if !ok {
		t.Fatal("NewArtwork rejected the PNG fixture")
	}
	if err := store.SaveArtwork(context.Background(), art); err != nil {
		t.Fatal(err)
	}
	handler := artworkMiddleware(store)(http.NotFoundHandler())
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, artworkThumbnailURL(art.ID), nil))

	if response.Code != http.StatusOK {
		t.Fatalf("thumbnail status = %d, want 200", response.Code)
	}
	if got := response.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("thumbnail content type = %q, want image/png", got)
	}
	if got := response.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("thumbnail cache control = %q", got)
	}
	config, format, err := image.DecodeConfig(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if format != "png" || config.Width != 512 || config.Height != 384 {
		t.Fatalf("thumbnail dimensions/format = %dx%d %s, want 512x384 png", config.Width, config.Height, format)
	}
}

func TestArtworkThumbnailPreservesSmallUnsupportedAndUndecodableImages(t *testing.T) {
	invalid := testPNG("truncated")
	data, mime, err := artworkThumbnail(library.Artwork{MIME: "image/png", Data: invalid})
	if err != nil || !bytes.Equal(data, invalid) || mime != "image/png" {
		t.Fatalf("undecodable artwork = %q, %q, %v; want original bytes and MIME", data, mime, err)
	}

	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 64, 32))); err != nil {
		t.Fatal(err)
	}
	small := encoded.Bytes()
	data, mime, err = artworkThumbnail(library.Artwork{MIME: "image/png", Data: small})
	if err != nil || !bytes.Equal(data, small) || mime != "image/png" {
		t.Fatalf("small artwork = %q, %q, %v; want original bytes and MIME", data, mime, err)
	}

	original := []byte("unchanged")
	data, mime, err = artworkThumbnail(library.Artwork{MIME: "image/gif", Data: original})
	if err != nil || !bytes.Equal(data, original) || mime != "image/gif" {
		t.Fatalf("unsupported artwork = %q, %q, %v; want original bytes and MIME", data, mime, err)
	}
}
