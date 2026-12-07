package overlay

import "math"

// roundCorners makes what is outside the card see-through: the pixels of
// pix, width×height of RGBA, past corners of radius r. The view draws the
// card with the same corners, over a background that fills the image.
func roundCorners(pix []byte, stride, width, height int, r float64) {
	n := int(math.Ceil(r))
	if n <= 0 || 2*n > width || 2*n > height || len(pix) < (height-1)*stride+width*4 {
		return
	}
	for y := range n {
		for x := range n {
			// How much of the pixel is inside the corner, from how far its
			// middle is from the middle of the corner's circle.
			cover := r - math.Hypot(r-float64(x)-0.5, r-float64(y)-0.5) + 0.5
			if cover >= 1 {
				continue
			}
			cover = max(cover, 0)
			for _, at := range [4][2]int{{x, y}, {width - 1 - x, y}, {x, height - 1 - y}, {width - 1 - x, height - 1 - y}} {
				a := &pix[at[1]*stride+at[0]*4+3]
				*a = uint8(float64(*a)*cover + 0.5)
			}
		}
	}
}

// cover is how much of the pixel at x, y is inside the rectangle from x0, y0
// to x1, y1 with corners of radius r, 0 to 1.
func cover(x, y int, x0, y0, x1, y1, r float64) float64 {
	px, py := float64(x)+0.5, float64(y)+0.5
	// How far inside the edges; in a corner, how far inside its circle.
	dx := min(px-x0, x1-px)
	dy := min(py-y0, y1-py)
	d := min(dx, dy)
	if dx < r && dy < r {
		d = r - math.Hypot(r-dx, r-dy)
	}
	return min(max(d+0.5, 0), 1)
}

// cardMask is what of an image of width×height pixels the cards cover, a
// byte a pixel: 255 inside one, 0 outside all, between on their edges. The
// cards are in the view's units, scale pixels each.
func cardMask(cards []card, width, height int, scale float64) []uint8 {
	mask := make([]uint8, width*height)
	for _, c := range cards {
		x0, y0 := float64(c.x)*scale, float64(c.y)*scale
		x1, y1 := float64(c.x+c.w)*scale, float64(c.y+c.h)*scale
		r := float64(c.r) * scale
		for y := max(int(y0), 0); y < min(int(math.Ceil(y1)), height); y++ {
			row := mask[y*width : (y+1)*width]
			for x := max(int(x0), 0); x < min(int(math.Ceil(x1)), width); x++ {
				if a := uint8(cover(x, y, x0, y0, x1, y1, r)*255 + 0.5); a > row[x] {
					row[x] = a
				}
			}
		}
	}
	return mask
}

// applyMask makes pix, RGBA of the mask's size, see-through where the mask
// is: what is drawn there is the background, which fills the image.
func applyMask(pix []byte, stride, width, height int, mask []uint8) {
	if len(mask) != width*height || len(pix) < (height-1)*stride+width*4 {
		return
	}
	for y := range height {
		row, m := pix[y*stride:], mask[y*width:(y+1)*width]
		for x, a := range m {
			switch a {
			case 255:
			case 0:
				row[x*4+3] = 0
			default:
				row[x*4+3] = uint8(uint(row[x*4+3]) * uint(a) / 255)
			}
		}
	}
}
