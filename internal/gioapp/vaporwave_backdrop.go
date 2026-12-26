//go:build !wails

package gioapp

import (
	"image"
	"math"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"golang.org/x/image/vector"
)

// One generated static landscape, never a decoded or downloaded image.
// Quantized dimensions prevent thrash while resizing. 1024x384 RGBA is
// bounded to 1.5 MiB of pixels, independent of the album artwork cache.
const vaporwaveMaxRasterWidth = 1024
const vaporwaveMaxRasterHeight = 384

type vaporwaveBackdropKey struct {
	size  image.Point
	skin  nativeVaporwaveSkin
	scene bool
}
type nativeVaporwaveBackdrop struct {
	key   vaporwaveBackdropKey
	image paint.ImageOp
}

func nativeVaporwaveRasterSize(w, h int) image.Point {
	if w <= 0 || h <= 0 {
		return image.Point{}
	}
	f := min(1.0, min(float64(vaporwaveMaxRasterWidth)/float64(w), float64(vaporwaveMaxRasterHeight)/float64(h)))
	bucket := func(v float64, limit int) int { return max(16, min(limit, int(math.Round(v/16))*16)) }
	return image.Pt(bucket(float64(w)*f, vaporwaveMaxRasterWidth), bucket(float64(h)*f, vaporwaveMaxRasterHeight))
}
func vaporwaveRasterHorizon(h int, scene bool) int {
	if scene {
		return h * 66 / 100
	}
	return h * 72 / 100
}
func renderVaporwaveBackdrop(key vaporwaveBackdropKey) *image.RGBA {
	w, h := key.size.X, key.size.Y
	c := key.skin
	horizon := vaporwaveRasterHorizon(h, key.scene)
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	span := func(y, x0, x1 int, col ink) {
		if y < 0 || y >= h {
			return
		}
		x0 = max(0, min(w, x0))
		x1 = max(x0, min(w, x1))
		for off, end := y*im.Stride+4*x0, y*im.Stride+4*x1; off < end; off += 4 {
			im.Pix[off] = col.R
			im.Pix[off+1] = col.G
			im.Pix[off+2] = col.B
			im.Pix[off+3] = 255
		}
	}
	for y := 0; y < h; y++ {
		col := c.Floor
		if y < horizon {
			col = blendTheme(c.Sky1, c.Sky2, 100*y/max(1, horizon))
		}
		span(y, 0, w, col)
	}
	for i := 0; i < 14; i++ {
		x := 8 + (i*71+13)%max(1, w-16)
		y := 5 + (i*39)%max(1, h*43/100)
		size := 1 + i%2
		for j := 0; j < size; j++ {
			span(y+j, x, x+size, blendTheme(c.Sky1, c.Sun1, 53))
		}
	}
	sr := min(w/7, h*42/100)
	cx := w * 68 / 100
	cy := sr + 7
	for dy := -sr; dy <= sr; dy++ {
		if dy*dy > sr*sr {
			continue
		}
		n := int(math.Sqrt(float64(sr*sr - dy*dy)))
		col := blendTheme(c.Sun1, c.Sun2, (dy+sr)*100/max(1, 2*sr))
		for i := 0; i < 5; i++ {
			yy := sr * (21 + i*14) / 100
			if dy >= yy && dy < yy+max(1, sr*(4+i*2)/100) {
				col = c.Sky2
				break
			}
		}
		span(cy+dy, cx-n, cx+n+1, col)
	}
	// A single reusable rasterizer is used for each batch of static paths.
	z := vector.NewRasterizer(w, h)
	polygon := func(points ...image.Point) {
		if len(points) < 3 {
			return
		}
		z.MoveTo(float32(points[0].X), float32(points[0].Y))
		for _, p := range points[1:] {
			z.LineTo(float32(p.X), float32(p.Y))
		}
		z.ClosePath()
	}
	polygon(image.Pt(0, horizon), image.Pt(0, horizon-h/16), image.Pt(w*12/100, horizon-h/6), image.Pt(w*23/100, horizon-h/14), image.Pt(w*34/100, horizon-h/8), image.Pt(w*48/100, horizon-h/38), image.Pt(w*65/100, horizon-h/12), image.Pt(w*75/100, horizon-h/24), image.Pt(w*89/100, horizon-h/7), image.Pt(w, horizon-h/13), image.Pt(w, horizon))
	z.Draw(im, im.Bounds(), image.NewUniform(c.Floor), image.Point{})
	// The ground occludes the sun below the horizon. Perspective ribs
	// are rasterized once as bounded scanline spans, including shallow rays.
	for y := horizon; y < h; y++ {
		span(y, 0, w, c.Floor)
	}
	vx := w * 59 / 100
	grid := blendTheme(c.Floor, c.Grid, 56)
	for i := 0; i <= 14; i++ {
		target := -w + i*3*w/14
		prev := vx
		for y := horizon + 1; y < h; y++ {
			at := vx + (target-vx)*(y-horizon)/max(1, h-horizon)
			span(y, min(prev, at), max(prev, at)+1, grid)
			prev = at
		}
	}
	span(horizon, 0, w, c.Grid)
	span(horizon+1, 0, w, c.Grid)
	z.Reset(w, h)
	palm := func(x, y, n int) {
		p := func(a, b int) image.Point { return image.Pt(x+a*n/100, y+b*n/100) }
		polygon(p(-3, 100), p(-5, 58), p(0, 18), p(5, 18), p(2, 59), p(4, 100))
		leaves := [6][6]image.Point{
			{{-8, -5}, {-37, -5}, {-55, 16}, {-33, 7}, {-18, 15}, {2, 20}},
			{{0, -12}, {-16, -23}, {-28, -18}, {-16, -9}, {-8, 7}, {2, 20}},
			{{17, -12}, {41, -6}, {58, 12}, {38, 4}, {21, 10}, {2, 20}},
			{{25, 9}, {43, 24}, {55, 44}, {36, 27}, {19, 23}, {2, 20}},
			{{-19, 14}, {-42, 29}, {-48, 53}, {-31, 36}, {-12, 25}, {2, 20}},
			{{10, -16}, {27, -23}, {34, -15}, {19, -8}, {14, 8}, {2, 20}},
		}
		for _, l := range leaves {
			a := p(2, 20)
			z.MoveTo(float32(a.X), float32(a.Y))
			for i := 0; i < 2; i++ {
				b, d, e := p(l[i*3].X, l[i*3].Y), p(l[i*3+1].X, l[i*3+1].Y), p(l[i*3+2].X, l[i*3+2].Y)
				z.CubeTo(float32(b.X), float32(b.Y), float32(d.X), float32(d.Y), float32(e.X), float32(e.Y))
			}
			z.ClosePath()
		}
	}
	n := h * 48 / 100
	palm(w*91/100, horizon-n+8, n)
	palm(w*80/100, horizon-n*3/4+6, n*3/4)
	if key.scene {
		palm(w/9, horizon-n+8, n)
	}
	z.Draw(im, im.Bounds(), image.NewUniform(c.Palm), image.Point{})
	return im
}
func (u *ui) drawCachedVaporwaveLandscape(g ctx, r image.Rectangle, scene bool) {
	if r.Empty() {
		return
	}
	key := vaporwaveBackdropKey{nativeVaporwaveRasterSize(r.Dx(), r.Dy()), u.vaporwaveSkin, scene}
	if u.vaporwaveBackdrop.key != key || u.vaporwaveBackdrop.image.Size().X == 0 {
		u.vaporwaveBackdrop = nativeVaporwaveBackdrop{key: key, image: paint.NewImageOp(renderVaporwaveBackdrop(key))}
	}
	area(g, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), func(g ctx) {
		defer clip.UniformRRect(image.Rectangle{Max: g.Constraints.Max}, px(g, 8)).Push(g.Ops).Pop()
		widget.Image{Src: u.vaporwaveBackdrop.image, Fit: widget.Fill, Position: layout.Center}.Layout(g)
	})
	c := u.vaporwaveSkin
	horizon := r.Min.Y + vaporwaveRasterHorizon(r.Dy(), scene)
	depth := r.Max.Y - horizon
	grid := blendTheme(c.Floor, c.Grid, 56)
	for i := 0; i < 8; i++ {
		f := math.Mod(float64(i)/8+u.vaporwavePhase/15, 1)
		if f < 0 {
			f += 1
		}
		yy := horizon + int(float64(depth)*f*f)
		rawBox(g, r.Min.X+1, yy, r.Dx()-2, 1, 0, grid)
	}
	for i := 0; i < 4; i++ {
		x := r.Min.X + r.Dx()*(14+i*9)/100
		y := r.Min.Y + 8 + r.Dy()*(5+i*3)/100
		t := int(42 + 30*math.Sin(u.vaporwavePhase+float64(i)*.82))
		rawBox(g, x, y, 2, 2, 1, blendTheme(c.Sky1, c.Sun1, t))
	}
}
