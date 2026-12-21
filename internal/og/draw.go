package og

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"

	xdraw "golang.org/x/image/draw"
)

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func rgb(hex uint32) color.RGBA {
	return color.RGBA{R: uint8((hex >> 16) & 0xff), G: uint8((hex >> 8) & 0xff), B: uint8(hex & 0xff), A: 255} // #nosec G115 -- every component is masked to one byte
}

func withAlpha(c color.RGBA, a float64) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: uint8(clamp01(a) * 255)}
}

// blend composites c with coverage cov (0..1) over the pixel at x, y.
func blend(img *image.RGBA, xPos, yPos int, paintColor color.RGBA, cov float64) {
	if cov <= 0 || !image.Pt(xPos, yPos).In(img.Rect) {
		return
	}
	alpha := cov * float64(paintColor.A) / 255
	if alpha <= 0 {
		return
	}
	i := img.PixOffset(xPos, yPos)
	p := img.Pix[i : i+4 : i+4]
	inv := 1 - alpha
	p[0] = uint8(float64(paintColor.R)*alpha + float64(p[0])*inv)
	p[1] = uint8(float64(paintColor.G)*alpha + float64(p[1])*inv)
	p[2] = uint8(float64(paintColor.B)*alpha + float64(p[2])*inv)
	p[3] = 255
}

// fillGradient paints a diagonal gradient from c0 (top left) to c1 (bottom right).
func fillGradient(img *image.RGBA, r image.Rectangle, c0, c1 color.RGBA) {
	w, h := float64(r.Dx()), float64(r.Dy())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			t := clamp01((float64(x-r.Min.X)/w*0.8 + float64(y-r.Min.Y)/h*0.6) / 1.4)
			i := img.PixOffset(x, y)
			img.Pix[i+0] = uint8(float64(c0.R)*(1-t) + float64(c1.R)*t)
			img.Pix[i+1] = uint8(float64(c0.G)*(1-t) + float64(c1.G)*t)
			img.Pix[i+2] = uint8(float64(c0.B)*(1-t) + float64(c1.B)*t)
			img.Pix[i+3] = 255
		}
	}
}

// glow adds a soft radial highlight.
func glow(img *image.RGBA, cx, cy, radius float64, config color.RGBA, strength float64) {
	b := img.Bounds()
	for y := max(b.Min.Y, int(cy-radius)); y < min(b.Max.Y, int(cy+radius)+1); y++ {
		for x := max(b.Min.X, int(cx-radius)); x < min(b.Max.X, int(cx+radius)+1); x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-cy) / radius
			if d < 1 {
				blend(img, x, y, config, strength*(1-d)*(1-d))
			}
		}
	}
}

// roundedCoverage is the anti-aliased coverage of a rounded rectangle at pixel (x, y).
func roundedCoverage(r image.Rectangle, radius float64, x, y int) float64 {
	cx, cy := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2
	hw, hh := float64(r.Dx())/2, float64(r.Dy())/2
	px, py := math.Abs(float64(x)+0.5-cx)-(hw-radius), math.Abs(float64(y)+0.5-cy)-(hh-radius)
	d := math.Hypot(math.Max(px, 0), math.Max(py, 0)) + math.Min(math.Max(px, py), 0) - radius
	return clamp01(0.5 - d)
}

func fillRounded(img *image.RGBA, r image.Rectangle, radius float64, c color.RGBA) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			blend(img, x, y, c, roundedCoverage(r, radius, x, y))
		}
	}
}

// shadow paints a soft drop shadow under a rounded rectangle.
func shadow(img *image.RGBA, r image.Rectangle, radius float64, spread int, c color.RGBA) {
	for i := spread; i > 0; i-- {
		grown := r.Inset(-i).Add(image.Pt(0, spread/2))
		fillRounded(img, grown, radius+float64(i), withAlpha(c, float64(c.A)/255*0.9/float64(spread)))
	}
}

type fitMode int

const (
	fitCover fitMode = iota
	fitContain
)

// drawPhoto scales src into r (cropping to fill, or fitting whole) with rounded corners.
func drawPhoto(dst *image.RGBA, r image.Rectangle, radius float64, src image.Image, mode fitMode, pad int) {
	inner := r.Inset(pad)
	sb := src.Bounds()
	if sb.Dx() == 0 || sb.Dy() == 0 || inner.Dx() <= 0 || inner.Dy() <= 0 {
		return
	}
	scaleX, scaleY := float64(inner.Dx())/float64(sb.Dx()), float64(inner.Dy())/float64(sb.Dy())

	switch mode {
	case fitCover:
		scale := math.Max(scaleX, scaleY)
		w, h := float64(sb.Dx())*scale, float64(sb.Dy())*scale
		scaled := image.NewRGBA(image.Rect(0, 0, int(math.Ceil(w)), int(math.Ceil(h))))
		xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), src, sb, xdraw.Src, nil)
		offX, offY := (scaled.Bounds().Dx()-inner.Dx())/2, (scaled.Bounds().Dy()-inner.Dy())/2
		for y := inner.Min.Y; y < inner.Max.Y; y++ {
			for x := inner.Min.X; x < inner.Max.X; x++ {
				cov := roundedCoverage(r, radius, x, y)
				c := scaled.RGBAAt(x-inner.Min.X+offX, y-inner.Min.Y+offY)
				blend(dst, x, y, color.RGBA{R: c.R, G: c.G, B: c.B, A: 255}, cov)
			}
		}
	case fitContain:
		fallthrough
	default:
		scale := math.Min(scaleX, scaleY)
		w, h := int(float64(sb.Dx())*scale), int(float64(sb.Dy())*scale)
		x0, y0 := inner.Min.X+(inner.Dx()-w)/2, inner.Min.Y+(inner.Dy()-h)/2
		target := image.Rect(x0, y0, x0+w, y0+h)
		scaled := image.NewRGBA(image.Rect(0, 0, w, h))
		xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), src, sb, xdraw.Src, nil)
		draw.Draw(dst, target, scaled, image.Point{}, draw.Over)
	}
}

// These transparent marks are exported from the same source as the website logo.
//
//go:embed mark.png
var lightPNG []byte

//go:embed mark-dark.png
var darkPNG []byte

var lightMark, darkMark = decodeMark(lightPNG), decodeMark(darkPNG)

func decodeMark(data []byte) image.Image {
	mark, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	return mark
}

func drawLogo(dst *image.RGBA, xPos, yPos, width int, mark image.Image, opacity uint8) {
	height := width * mark.Bounds().Dy() / mark.Bounds().Dx()
	box := image.Rect(xPos, yPos, xPos+width, yPos+height)
	opts := &xdraw.Options{SrcMask: image.NewUniform(color.Alpha{A: opacity})}
	xdraw.CatmullRom.Scale(dst, box, mark, mark.Bounds(), draw.Over, opts)
}
