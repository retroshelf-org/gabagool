package ui

type MenuItem struct {
	Text               string
	Detail             string // Muted text drawn at the row's right edge
	Subtitle           string // A smaller muted line under Text; a list with one has taller rows
	Selected           bool
	Focused            bool
	NotMultiSelectable bool
	NotReorderable     bool
	Metadata           interface{}
	ImageFilename      string
	BackgroundFilename string
}
