package overlay

import (
	"math"

	"yourmodule/pkg/openvr" // templates/openvr
)

// beamAspect is how many times longer than wide a beam is: its width is set
// from its length.
const beamAspect = 160

// beamImage is the beam's picture, RGBA: a light line with soft edges, that
// fades in from the controller.
func beamImage() (pix []byte, w, h int) {
	w, h = 6, 6*beamAspect
	pix = make([]byte, w*h*4)
	edge := [6]float32{0.25, 0.8, 1, 1, 0.8, 0.25}
	for y := 0; y < h; y++ {
		// The top of the picture is the far end, at the keyboard.
		along := float32(h-1-y) / float32(h-1)
		fade := min(1, 0.25+along*3)
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			pix[i], pix[i+1], pix[i+2] = 150, 205, 255
			pix[i+3] = byte(255 * edge[x] * fade)
		}
	}
	return pix, w, h
}

// beamAt is where a beam of length meters sits from its controller: along
// the pointing direction, -Z, turned about it to face eye, the headset as
// the controller sees it. An overlay shows from its front only.
func beamAt(length float32, eye vec3) openvr.Matrix34 {
	up := vec3{0, 0, -1}
	mid := up.scale(length / 2)
	normal := eye.sub(mid)
	normal = normal.sub(up.scale(normal.dot(up)))
	if l := normal.length(); l > 1e-4 {
		normal = normal.scale(1 / l)
	} else {
		normal = vec3{0, 1, 0}
	}
	right := up.cross(normal)
	var m openvr.Matrix34
	for r := 0; r < 3; r++ {
		m[r] = [4]float32{right[r], up[r], normal[r], mid[r]}
	}
	return m
}

// drawPointer marks where a controller points on the image, RGBA pixels of
// stride bytes a row: a ring in the beam's color around a light dot, with a
// dark rim to show on a light key; filled and smaller while it presses.
func drawPointer(pix []byte, stride, w, h int, x, y float32, pressed bool) {
	r := float32(18)
	if pressed {
		r = 13
	}
	blue, white, dark := [3]float32{110, 185, 255}, [3]float32{255, 255, 255}, [3]float32{12, 14, 20}
	for py := int(y - r - 3); py <= int(y+r+3); py++ {
		for px := int(x - r - 3); px <= int(x+r+3); px++ {
			if px < 0 || py < 0 || px >= w || py >= h {
				continue
			}
			dx, dy := float32(px)+0.5-x, float32(py)+0.5-y
			d := float32(math.Sqrt(float64(dx*dx + dy*dy)))
			var c [3]float32
			a := float32(1)
			switch {
			case d <= 3.5:
				c = white
			case d <= r-5 && !pressed:
				// The key shows through the middle of the ring.
				c, a = white, 0.12
			case d <= r-5:
				c, a = blue, 0.75
			case d <= r-1:
				c = blue
			case d <= r+1:
				c = dark
			case d <= r+2:
				c, a = dark, r+2-d
			default:
				continue
			}
			i := py*stride + px*4
			for k := 0; k < 3; k++ {
				pix[i+k] = byte(float32(pix[i+k])*(1-a) + c[k]*a)
			}
		}
	}
}
