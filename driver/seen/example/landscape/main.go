package main

import (
	"bytes"
	_ "embed"
	"math"
	"os"
	"time"

	"gioui.org/app"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/vibrantgio/seen"
	"github.com/vibrantgio/seen/context/gio"
	"github.com/vibrantgio/seen/drag"
	"github.com/vibrantgio/seen/layer/bsort"
	"github.com/vibrantgio/seen/matrix"
	"github.com/vibrantgio/seen/quaternion"
	"github.com/vibrantgio/seen/zoom"
	"github.com/vibrantgio/svg/driver"
	svgseen "github.com/vibrantgio/svg/driver/seen"
	"github.com/vibrantgio/svg/parser"
)

//go:embed island.svg
var islandSVG []byte

//go:embed cape.svg
var capeSVG []byte

func main() {
	go landscape()
	app.Main()
}

func landscape() {
	width, height := unit.Dp(800), unit.Dp(800)
	window := new(app.Window)
	window.Option(app.Title("Seen - spinning SVG landscapes"), app.Size(width, height))

	size := float64(height)

	objects := []seen.Object{
		object(islandSVG, "island", svgseen.Depth(0.1)),
		object(capeSVG, "cape", svgseen.Depth(0.1)),
	}
	// Both poses are set once, before the first render, so the bsort BSP
	// tree never rebuilds.
	gap := size * 0.08
	for _, o := range objects {
		o.SetScale(size*0.3, size*0.3, size*0.3)
	}
	objects[0].SetTranslation(0, 0, gap)
	objects[1].SetTranslation(0, 0, -gap)
	objects[1].SetRotation(quaternion.RotY(math.Pi))

	scene := seen.NewDefaultScene()
	for _, o := range objects {
		scene.Group.Add(o)
	}

	layer := bsort.NewLayerForScene(scene)
	context := gio.NewContext(window, layer)

	rotate := func(dy, dx float64) {
		camera := &scene.Camera
		camera.SetRotation(quaternion.RotY(dy).RotX(dx).Mul(camera.Rotation()))
	}

	context.Animate().OnBefore(func(t, dt time.Duration) {
		rotate(float64(dt.Milliseconds())*7e-4, 0)
	}).Start()

	context.Drag(drag.Inertia(true)).On(func(e drag.Event) {
		rotate(e.Dx/150, e.Dy/150)
		context.Render()
	})

	// Zoom in the camera, not the objects. Scaling objects about their own
	// origins leaves the back-to-back gap fixed in world units, so the
	// medallions drift apart when zooming out. Every object change would
	// also rebuild the bsort tree.
	zoomFactor := 1.0
	context.Zoom().On(func(e zoom.Event) {
		zoomFactor *= e.Zoom
	})

	widget := gio.Widget(context, func(w, h unit.Dp) {
		scene.FitCenter(0, 0, float64(w), float64(h))
		scene.Camera.Norm = matrix.Scale(zoomFactor, zoomFactor, 1).Mul(scene.Camera.Norm)
	})

	ops := new(op.Ops)
	for {
		switch e := window.Event().(type) {
		case app.DestroyEvent:
			os.Exit(0)
		case app.FrameEvent:
			gtx := app.NewContext(ops, e)
			widget(gtx)
			e.Frame(ops)
		}
	}
}

func object(markup []byte, kind string, options ...svgseen.Option) seen.Object {
	icon, err := parser.NewParser(parser.IgnoreErrorMode).ParseStream(bytes.NewReader(markup))
	if err != nil {
		panic(err)
	}
	drawer := svgseen.NewDrawer(options...)
	driver.Draw(drawer, icon, 1.0)
	return drawer.Object(kind)
}
