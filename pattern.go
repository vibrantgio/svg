package svg

// A nil value indicates that the function (fill or stroke) is off.
type Pattern interface {
	IsPattern()
}
