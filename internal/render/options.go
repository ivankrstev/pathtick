package render

// Options controls how a checklist is rendered.
type Options struct {
	Title string
	Flat  bool // Lists descendants at one level using paths relative to the root.
}
