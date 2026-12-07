package overlay

import (
	"math"
	"time"

	"yourmodule/pkg/openvr" // templates/openvr
)

// Moving the overlay by hand: a controller that points at it, or is held
// close to it, takes it along while its grip is squeezed, and it stays where
// it is let go. Where that is, from the headset or from the hand the overlay
// is fixed to, is kept as the overlay's place from then on.

// While it is held so, the thumbstick of that controller pushes it away,
// forward, and pulls it closer, back, along where the controller points.
const (
	// stickDead is how far the stick is pushed before it counts.
	stickDead = 0.25
	// pushSpeed is how fast the stick held all the way moves the overlay: by
	// this much of how far it is, a second, and as if it were pushMin away
	// when closer. pushNear and pushFar are how close and how far it goes.
	pushSpeed = 1.2
	pushMin   = 0.3
	pushNear  = 0.08
	pushFar   = 10.0
)

// push moves at, where the overlay held is from the hand, along dir, the
// way the hand points, by the stick held at stick, forward when positive,
// for dt. It reports whether that moved it.
func push(at openvr.Matrix34, dir vec3, stick float32, dt time.Duration) (openvr.Matrix34, bool) {
	held := float32(math.Abs(float64(stick)))
	if held <= stickDead || dt <= 0 {
		return at, false
	}
	held = min((held-stickDead)/(1-stickDead), 1)
	if stick < 0 {
		held = -held
	}
	// A turn that took long is not a jump.
	secs := float32(min(dt, 100*time.Millisecond).Seconds())
	far := column(at, 3).dot(dir)
	// One grabbed past where the stick takes it is not brought back in.
	to := min(max(far+held*pushSpeed*max(far, pushMin)*secs, min(far, pushNear)), max(far, pushFar))
	if to == far {
		return at, false
	}
	for r := 0; r < 3; r++ {
		at[r][3] += dir[r] * (to - far)
	}
	return at, true
}

// invert returns the inverse of a rigid transform: a rotation and a move.
func invert(m openvr.Matrix34) openvr.Matrix34 {
	var out openvr.Matrix34
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			out[r][c] = m[c][r]
		}
	}
	for r := 0; r < 3; r++ {
		out[r][3] = -(out[r][0]*m[0][3] + out[r][1]*m[1][3] + out[r][2]*m[2][3])
	}
	return out
}

type vec3 [3]float32

func column(m openvr.Matrix34, c int) vec3 { return vec3{m[0][c], m[1][c], m[2][c]} }

func (a vec3) sub(b vec3) vec3      { return vec3{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func (a vec3) add(b vec3) vec3      { return vec3{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }
func (a vec3) scale(s float32) vec3 { return vec3{a[0] * s, a[1] * s, a[2] * s} }
func (a vec3) dot(b vec3) float32   { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

// apply is the point p moved by the transform m.
func apply(m openvr.Matrix34, p vec3) vec3 {
	var out vec3
	for r := 0; r < 3; r++ {
		out[r] = m[r][0]*p[0] + m[r][1]*p[1] + m[r][2]*p[2] + m[r][3]
	}
	return out
}

func (a vec3) cross(b vec3) vec3 {
	return vec3{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}
func (a vec3) length() float32 { return float32(math.Sqrt(float64(a.dot(a)))) }

// pointReach is how far a controller points at the overlay from: across any
// room.
const pointReach = 50.0

// pointAt is where a controller at pose points on the overlay at abs, width
// meters wide and aspect times as tall: u and v from its top-left corner,
// each 0 to 1, and how far along the pointing direction.
func pointAt(pose, abs openvr.Matrix34, width, aspect float32) (u, v, dist float32, ok bool) {
	from, center := column(pose, 3), column(abs, 3)
	dir := column(pose, 2).scale(-1)
	normal := column(abs, 2)
	facing := dir.dot(normal)
	// From the front only: the overlay faces along its +Z.
	if facing > -1e-4 {
		return 0, 0, 0, false
	}
	t := center.sub(from).dot(normal) / facing
	if t <= 0 || t > pointReach {
		return 0, 0, 0, false
	}
	hit := from.add(dir.scale(t)).sub(center)
	height := width * aspect
	u = hit.dot(column(abs, 0))/width + 0.5
	v = 0.5 - hit.dot(column(abs, 1))/height
	if u < 0 || u > 1 || v < 0 || v > 1 {
		return 0, 0, 0, false
	}
	return u, v, t, true
}

func flatten(m openvr.Matrix34) [12]float32 {
	var out [12]float32
	for r := 0; r < 3; r++ {
		copy(out[r*4:], m[r][:])
	}
	return out
}

func unflatten(v [12]float32) openvr.Matrix34 {
	var m openvr.Matrix34
	for r := 0; r < 3; r++ {
		copy(m[r][:], v[r*4:r*4+4])
	}
	return m
}

func clamp(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}

// rotateX is a rotation about the X axis: a positive angle tips the top of
// the overlay away from the viewer.
func rotateX(rad float64) openvr.Matrix34 {
	s, c := float32(math.Sin(rad)), float32(math.Cos(rad))
	return openvr.Matrix34{{1, 0, 0, 0}, {0, c, -s, 0}, {0, s, c, 0}}
}

func translate(x, y, z float32) openvr.Matrix34 {
	m := openvr.Identity()
	m[0][3], m[1][3], m[2][3] = x, y, z
	return m
}

// Default places, from what the overlay is fixed to.

// frontOfHead is in front of the headset, dist meters away, a little below
// the eyes and tipped up toward them.
func frontOfHead(dist float32) openvr.Matrix34 {
	d := max(dist, 0.3)
	return translate(0, -0.25*d, -d).Mul(rotateX(-20 * math.Pi / 180))
}

// onHand is above a controller, lying back like a tablet held in that hand,
// for the other hand to point at.
func onHand(dist float32) openvr.Matrix34 {
	return translate(0, 0.06, -dist).Mul(rotateX(-55 * math.Pi / 180))
}

// card is a part of the view that is drawn, in the view's units, with corners
// of radius r: what cardMask (corners.go) keeps of the image.
type card struct {
	x, y, w, h, r float32
}
