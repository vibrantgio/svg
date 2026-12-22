package svg

import (
	"github.com/vibrantgio/svg/matrix"
	"golang.org/x/image/math/fixed"
)

type matrixAdder struct {
	path *Path
	M    matrix.Matrix2D
}

func (t *matrixAdder) Reset() {
	t.M = matrix.Identity
}

func (t *matrixAdder) Start(a fixed.Point26_6) {
	t.path.Start(t.M.TFixed(a))
}

func (t *matrixAdder) Line(b fixed.Point26_6) {
	t.path.Line(t.M.TFixed(b))
}

func (t *matrixAdder) QuadBezier(b, c fixed.Point26_6) {
	t.path.QuadBezier(t.M.TFixed(b), t.M.TFixed(c))
}

func (t *matrixAdder) CubeBezier(b, c, d fixed.Point26_6) {
	t.path.CubeBezier(t.M.TFixed(b), t.M.TFixed(c), t.M.TFixed(d))
}
