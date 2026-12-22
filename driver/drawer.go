package driver

import (
	"golang.org/x/image/math/fixed"

	"github.com/vibrantgio/svg"
)

// A caller describes a single path by calling Clear, SetWinding, the path
// building methods (Start / Line / QuadBezier / CubeBezier / Close), then
// Fill and/or Stroke. Fill and Stroke may each consume the path, so backends
// that cannot re-use their internal path representation must buffer the
// ops internally and replay them on each call.
//
// Transformations are already applied to the points before they reach the
// drawer.
type DrawerNG interface {
	Clear()

	// If useNonZeroWinding is false, the even-odd rule is used.
	SetWinding(useNonZeroWinding bool)

	SetStrokeOptions(options StrokeOptions)

	Start(a fixed.Point26_6)

	Line(b fixed.Point26_6)

	QuadBezier(b, c fixed.Point26_6)

	CubeBezier(b, c, d fixed.Point26_6)

	Close()

	Fill(color svg.Pattern, opacity float64)

	Stroke(color svg.Pattern, opacity float64)
}

// When a backend implements it, driver.Draw calls FillAndStroke in place of
// Fill and Stroke for a path that has both a fill and a stroke.
type FillAndStroker interface {
	FillAndStroke(fillCol svg.Pattern, fillOp float64,
		strokeCol svg.Pattern, strokeOp float64)
}

type StrokeOptions struct {
	LineWidth fixed.Int26_6
	Dash      svg.DashOptions
	Join      svg.JoinOptions
}
