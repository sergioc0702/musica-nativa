package main

import (
	"bytes"
	"fmt"
	"github.com/nfnt/resize"
	"github.com/tc-hib/winres"
	"image/png"
	"os"
)

func main() {
	if err := generate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func generate() error {
	source, err := os.ReadFile("build/branding/android-launcher.png")
	if err != nil {
		return err
	}
	img, err := png.Decode(bytes.NewReader(source))
	if err != nil {
		return err
	}
	var out bytes.Buffer
	if err = png.Encode(&out, resize.Resize(512, 512, img, resize.Lanczos3)); err != nil {
		return err
	}
	if err = os.WriteFile("build/appicon.png", out.Bytes(), 0644); err != nil {
		return err
	}
	ico, err := winres.NewIconFromResizedImage(img, []int{16, 24, 32, 40, 48, 64, 96, 128, 192, 256})
	if err != nil {
		return err
	}
	out.Reset()
	if err = ico.SaveICO(&out); err != nil {
		return err
	}
	return os.WriteFile("build/windows/icon.ico", out.Bytes(), 0644)
}
