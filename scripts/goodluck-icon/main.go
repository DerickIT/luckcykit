// Command goodluck-icon rasterizes the 1024px LuckyTV desktop icon without
// external image tooling, so the PNG stays reproducible from source.
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

const (
	size       = 1024
	samples    = 4
	sampleStep = 1.0 / samples
)

var (
	iconRed   = color.NRGBA{0xE3, 0x4A, 0x4F, 0xFF}
	iconDeep  = color.NRGBA{0x8F, 0x20, 0x26, 0xFF}
	iconGold  = color.NRGBA{0xF6, 0xD2, 0x8A, 0xFF}
	iconCream = color.NRGBA{0xFF, 0xF8, 0xF2, 0xFF}
)

// Each clover leaf is a rounded two-lobe head (two overlapping circles) joined
// to a wedge that tapers into the centre, so four leaves read as a clover with
// a notch at every tip and a V gap between neighbouring leaves.
const (
	cloverCenterX     = 512.0
	cloverCenterY     = 512.0
	leafLobeRadius    = 100.0
	leafLobeOffset    = 72.0
	leafLobeDistance  = 260.0
	leafRootRadius    = 18.0
	leafRootHalfWidth = 26.0
)

func main() {
	if len(os.Args) != 2 {
		panic("usage: go run ./scripts/goodluck-icon <output.png>")
	}
	canvas := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		for x := range size {
			canvas.SetNRGBA(x, y, average(x, y))
		}
	}
	file, err := os.Create(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer file.Close()
	if err := png.Encode(file, canvas); err != nil {
		panic(err)
	}
}

func average(x, y int) color.NRGBA {
	var r, g, b, a float64
	for sy := range samples {
		for sx := range samples {
			red, green, blue, alpha := pixel(float64(x)+float64(sx)*sampleStep, float64(y)+float64(sy)*sampleStep)
			r += red * alpha
			g += green * alpha
			b += blue * alpha
			a += alpha
		}
	}
	total := float64(samples * samples)
	if a == 0 {
		return color.NRGBA{}
	}
	return color.NRGBA{clamp(r / a), clamp(g / a), clamp(b / a), clamp(a / total * 255)}
}

// pixel composites the icon layers front to back at one sub-sample.
func pixel(x, y float64) (float64, float64, float64, float64) {
	if !roundedRect(x, y, 32, 32, 992, 992, 230) {
		return 0, 0, 0, 0
	}
	gradient := (x + y) / (2 * size)
	red, green, blue := mix(iconRed, iconDeep, gradient)

	if roundedRect(x, y, 70, 70, 954, 954, 200) && !roundedRect(x, y, 82, 82, 942, 942, 188) {
		red, green, blue = mixRGB(red, green, blue, iconGold, 0.72)
	}
	if insideClover(x, y) {
		red, green, blue = float64(iconCream.R), float64(iconCream.G), float64(iconCream.B)
	}
	return red, green, blue, 1
}

// insideClover tests four heart-shaped leaves rotated by 90 degrees around the
// centre, each with its cusp at the centre and its lobes pointing outward.
func insideClover(x, y float64) bool {
	dx, dy := x-cloverCenterX, y-cloverCenterY
	if dx*dx+dy*dy <= leafRootRadius*leafRootRadius {
		return true
	}
	for quarter := 0; quarter < 4; quarter++ {
		angle := float64(quarter) * math.Pi / 2
		sin, cos := math.Sincos(angle)
		if insideLeaf(dx*cos+dy*sin, dx*sin-dy*cos) {
			return true
		}
	}
	return false
}

// insideLeaf works in leaf-local pixels where the leaf points toward -Y with
// its root at the origin: two lobe circles plus the wedge between them.
func insideLeaf(x, y float64) bool {
	if math.Hypot(x-leafLobeOffset, y+leafLobeDistance) <= leafLobeRadius {
		return true
	}
	if math.Hypot(x+leafLobeOffset, y+leafLobeDistance) <= leafLobeRadius {
		return true
	}
	if y > 0 || y < -leafLobeDistance {
		return false
	}
	half := leafRootHalfWidth + (leafLobeOffset-leafRootHalfWidth)*(-y)/leafLobeDistance
	return math.Abs(x) <= half
}

func mixRGB(r, g, b float64, top color.NRGBA, t float64) (float64, float64, float64) {
	return r*(1-t) + float64(top.R)*t, g*(1-t) + float64(top.G)*t, b*(1-t) + float64(top.B)*t
}

func mix(a, b color.NRGBA, t float64) (float64, float64, float64) {
	return float64(a.R)*(1-t) + float64(b.R)*t, float64(a.G)*(1-t) + float64(b.G)*t, float64(a.B)*(1-t) + float64(b.B)*t
}

func clamp(value float64) uint8 {
	if value < 0 {
		return 0
	}
	if value > 255 {
		return 255
	}
	return uint8(math.Round(value))
}

func roundedRect(x, y, left, top, right, bottom, radius float64) bool {
	if x < left || x > right || y < top || y > bottom {
		return false
	}
	innerLeft, innerRight := left+radius, right-radius
	innerTop, innerBottom := top+radius, bottom-radius
	if (x >= innerLeft && x <= innerRight) || (y >= innerTop && y <= innerBottom) {
		return true
	}
	cx := math.Min(math.Max(x, innerLeft), innerRight)
	cy := math.Min(math.Max(y, innerTop), innerBottom)
	return math.Hypot(x-cx, y-cy) <= radius
}
