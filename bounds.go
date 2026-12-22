package svg

type ViewBox struct{ X, Y, W, H float64 }

// The arguments dx,dy are the width and height of a rectangle (with X and Y
// both 0.0), and ax,ay are the alignment in it: {ax:0.0,ay:0.0} is left/top
// and {ax:1.0,ay:1.0} is right/bottom. The aspect ratio is kept.
func (viewbox ViewBox) AspectMeet(dx, dy, ax, ay float64) (X, Y, W, H float64) {
	aspect := viewbox.W / viewbox.H
	if dx/dy < aspect {
		h := dx / aspect
		return 0, (dy - h) * ay, dx, h
	} else {
		w := dy * aspect
		return (dx - w) * ax, 0, w, dy
	}
}
