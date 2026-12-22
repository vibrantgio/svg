package svg

import "encoding/xml"

type Definition struct {
	ID, Tag string
	Attrs   []xml.Attr
}
