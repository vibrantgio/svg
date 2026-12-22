package svg

import (
	"fmt"

	"golang.org/x/image/math/fixed"
)

type Operation interface {
	fmt.Stringer
}

type OpMoveTo fixed.Point26_6

func (op OpMoveTo) String() string {
	return fmt.Sprintf("M%4.3f,%4.3f", float32(op.X)/64, float32(op.Y)/64)
}

type OpLineTo fixed.Point26_6

func (op OpLineTo) String() string {
	return fmt.Sprintf("L%4.3f,%4.3f", float32(op.X)/64, float32(op.Y)/64)
}

type OpQuadTo [2]fixed.Point26_6

func (op OpQuadTo) String() string {
	return fmt.Sprintf("Q%4.3f,%4.3f,%4.3f,%4.3f", float32(op[0].X)/64, float32(op[0].Y)/64,
		float32(op[1].X)/64, float32(op[1].Y)/64)
}

type OpCubicTo [3]fixed.Point26_6

func (op OpCubicTo) String() string {
	return fmt.Sprintf("C%4.3f,%4.3f,%4.3f,%4.3f,%4.3f,%4.3f", float32(op[0].X)/64, float32(op[0].Y)/64,
		float32(op[1].X)/64, float32(op[1].Y)/64, float32(op[2].X)/64, float32(op[2].Y)/64)
}

type OpClose struct{}

func (op OpClose) String() string {
	return "Z"
}
