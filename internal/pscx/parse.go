// Package pscx reads PSCAD cases (.pscx) and rebuilds their electrical topology from the drawing; the file format is
// described in sld-editor's docs/PSCX_FORMAT.md.
package pscx

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Point is a canvas position in PSCAD units.
type Point struct{ X, Y int }

// Param is one <param> of a paramlist, as written in the file.
type Param struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

// Params is a paramlist in file order.
type Params []Param

// Get returns the value of the named parameter, "" when there is none.
func (p Params) Get(name string) string {
	for _, v := range p {
		if v.Name == name {
			return v.Value
		}
	}
	return ""
}

// Case is a parsed PSCAD project.
type Case struct {
	Name, Version, Target string
	Settings              Params
	Definitions           []*Definition
	byName                map[string]*Definition
}

// Definition returns the local definition of that name, nil when the case has none.
func (c *Case) Definition(name string) *Definition { return c.byName[name] }

// Definition is a local definition: a module, a line's row definition or a user component.
type Definition struct {
	Class    string   `xml:"classid,attr"`
	Name     string   `xml:"name,attr"`
	Params   Params   `xml:"paramlist>param"`
	SvgPorts []Port   `xml:"svg>port"`
	Canvas   *Canvas  `xml:"schematic"`
	Scripts  []Script `xml:"script>segment"`
}

// Port is a connection point a local definition declares.
type Port struct {
	Name string `xml:"name,attr"`
	X    int    `xml:"x,attr"`
	Y    int    `xml:"y,attr"`
	Mode string `xml:"mode,attr"`
	Type string `xml:"type,attr"`
}

// ElectricalPorts returns the definition's external electrical ports, in declaration order.
func (d *Definition) ElectricalPorts() []Port {
	var out []Port
	for _, p := range d.SvgPorts {
		if p.Mode == "Electrical" && p.Type != "Ground" {
			out = append(out, p)
		}
	}
	return out
}

// Script is one segment of a definition's script.
type Script struct {
	Name string `xml:"name,attr"`
	Text string `xml:",chardata"`
}

// Canvas is the drawing of a definition.
type Canvas struct {
	Class    string    `xml:"classid,attr"`
	Users    []*User   `xml:"User"`
	Wires    []*Wire   `xml:"Wire"`
	Stickies []*Sticky `xml:"Sticky"`
}

// User is a placed component.
type User struct {
	Defn   string `xml:"defn,attr"`
	X      int    `xml:"x,attr"`
	Y      int    `xml:"y,attr"`
	Orient int    `xml:"orient,attr"`
	Params Params `xml:"paramlist>param"`

	// key identifies a component taken out of a module (Key).
	key string
}

// Key identifies the component within its case, for the answers to the import's questions.
func (u *User) Key() string {
	if u.key != "" {
		return u.key
	}
	return fmt.Sprintf("%s@%d,%d", u.Defn, u.X, u.Y)
}

// Split returns the library and the name of the component's definition.
func (u *User) Split() (lib, name string) {
	lib, name, _ = strings.Cut(u.Defn, ":")
	return lib, name
}

// Wire is a busbar ("Bus"), a wire ("WireOrthogonal") or a line drawn on the canvas ("TLine").
type Wire struct {
	Class    string   `xml:"classid,attr"`
	X        int      `xml:"x,attr"`
	Y        int      `xml:"y,attr"`
	Vertices []Vertex `xml:"vertex"`
	Params   Params   `xml:"paramlist>param"`
	User     *User    `xml:"User"`

	key string
}

// Key identifies a busbar or line within its case.
func (w *Wire) Key() string {
	if w.key != "" {
		return w.key
	}
	return wireKey(w)
}

func wireKey(w *Wire) string {
	var at Point
	if p := w.Points(); len(p) > 0 {
		at = p[0]
	}
	name := w.Params.Get("Name")
	if w.User != nil {
		name = w.User.Params.Get("Name")
	}
	return fmt.Sprintf("%s:%s@%d,%d", w.Class, name, at.X, at.Y)
}

// Vertex is a wire vertex relative to the wire's position.
type Vertex struct {
	X int `xml:"x,attr"`
	Y int `xml:"y,attr"`
}

// Points returns the wire's vertices as canvas positions.
func (w *Wire) Points() []Point {
	out := make([]Point, len(w.Vertices))
	for i, v := range w.Vertices {
		out[i] = Point{w.X + v.X, w.Y + v.Y}
	}
	return out
}

// Sticky is a note.
type Sticky struct {
	X      int    `xml:"x,attr"`
	Y      int    `xml:"y,attr"`
	Params Params `xml:"paramlist>param"`
	Text   string `xml:",chardata"`
}

// ErrNoMain says the case has no Main canvas.
var ErrNoMain = errors.New("pscx: the case has no Main canvas")

// Main returns the main schematic, or ErrNoMain.
func (c *Case) Main() (*Canvas, error) {
	if d := c.byName["Main"]; d != nil && d.Canvas != nil {
		return d.Canvas, nil
	}
	return nil, ErrNoMain
}

// Parse reads a .pscx document.
func Parse(r io.Reader) (*Case, error) {
	var doc struct {
		XMLName    xml.Name `xml:"project"`
		Name       string   `xml:"name,attr"`
		Version    string   `xml:"version,attr"`
		Target     string   `xml:"Target,attr"`
		Paramlists []struct {
			Name   string `xml:"name,attr"`
			Params Params `xml:"param"`
		} `xml:"paramlist"`
		Definitions []*Definition `xml:"definitions>Definition"`
	}
	d := xml.NewDecoder(r)
	d.CharsetReader = func(label string, in io.Reader) (io.Reader, error) {
		return nil, fmt.Errorf("unsupported encoding %s", strconv.Quote(label))
	}
	if err := d.Decode(&doc); err != nil {
		return nil, fmt.Errorf("pscx: %w", err)
	}
	c := &Case{Name: doc.Name, Version: doc.Version, Target: doc.Target, Definitions: doc.Definitions, byName: map[string]*Definition{}}
	for _, p := range doc.Paramlists {
		if p.Name == "Settings" {
			c.Settings = p.Params
		}
	}
	for _, def := range doc.Definitions {
		c.byName[def.Name] = def
	}
	return c, nil
}
