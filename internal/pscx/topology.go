package pscx

import (
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Component kinds.
const (
	KindLibrary = "library" // a component of the port table
	KindModule  = "module"  // a local module with electrical ports that is not a line
	KindUnknown = "unknown" // a library component the port table lacks
)

// Connection is one port of a component or line.
type Connection struct {
	Name string
	At   Point
	// Net is the 1-based id of the node the port is on, 0 for a signal port.
	Net    int
	Signal bool
	// SignalNet is the 1-based id of a signal port's control net.
	SignalNet int
	// Open says an equipment port reaches no bus, ground or other equipment.
	Open bool
}

// Component is a placed component of the main canvas, other than a line.
type Component struct {
	Kind        string
	User        *User
	Ports       []Connection
	PassThrough bool
	Ground      bool
}

// Port returns the named port, nil when the component has none.
func (c *Component) Port(name string) *Connection {
	for i := range c.Ports {
		if c.Ports[i].Name == name {
			return &c.Ports[i]
		}
	}
	return nil
}

// Line is a transmission line between two nodes.
type Line struct {
	Name string
	// Wrapper is the line component holding the name, length and frequency: the TLine's user, or a coupled PI's.
	Wrapper *User
	// Row is the line's row definition (TLine), or its coupled PI definition.
	Row     *Definition
	Coupled bool
	// Module is the module placed on the main canvas around the line, nil for a line drawn on the canvas.
	Module *User
	// Key identifies the line within its case.
	Key string
	// Vertices is the drawn path of a line on the main canvas.
	Vertices []Point
	Ends     []Connection
}

// Bus is a busbar.
type Bus struct {
	Name   string
	Wire   *Wire
	Points []Point
	Net    int
}

// Net is an electrical node rebuilt from the drawing.
type Net struct {
	ID       int
	Buses    []int // indexes into Topology.Buses
	Grounded bool
	// Equipment counts the ports on the node, grounds and meters aside.
	Equipment int
}

// Topology is the main canvas of a case with its connections.
type Topology struct {
	Buses      []*Bus
	Components []*Component
	Lines      []*Line
	Nets       []Net
	// Taps pairs each constant block with a transformer's tap input.
	Taps []Tap
	// Modules are the local modules without electrical ports.
	Modules []*User
	// Unknown counts the components the port table lacks, by definition.
	Unknown map[string]int

	// Flattened are the modules whose contents were taken onto the main canvas, each in a block of its own.
	Flattened []*Module

	// conflicts is found on first use, on the connections as drawn.
	conflicts []NameConflict
	// canvas is the main canvas with the flattened modules' contents.
	canvas *Canvas
	// wires is the electrical wire graph, for tracing how a port reaches its node.
	wires map[Point][]wireStep
}

// BusNames returns the names of the buses on the node.
func (t *Topology) BusNames(net int) []string {
	if net <= 0 || net > len(t.Nets) {
		return nil
	}
	var out []string
	for _, i := range t.Nets[net-1].Buses {
		out = append(out, t.Buses[i].Name)
	}
	return out
}

type unionFind []int

func (u *unionFind) add() int {
	*u = append(*u, len(*u))
	return len(*u) - 1
}

func (u unionFind) find(i int) int {
	for u[i] != i {
		u[i] = u[u[i]]
		i = u[i]
	}
	return i
}

func (u unionFind) join(a, b int) { u[u.find(a)] = u.find(b) }

// Connect rebuilds the connections of the case's main canvas (docs/PSCX_FORMAT.md §2) with the library ports in table.
func Connect(c *Case, table PortTable) (*Topology, error) {
	t := &Topology{Unknown: map[string]int{}, wires: map[Point][]wireStep{}}
	main, links, err := t.flatten(c, table)
	if err != nil {
		return nil, err
	}
	t.canvas = main
	var uf unionFind
	var points []Point
	ids := map[Point]int{}
	node := func(p Point) int {
		id, ok := ids[p]
		if !ok {
			id = uf.add()
			ids[p] = id
			points = append(points, p)
		}
		return id
	}

	var segments [][2]Point
	for _, w := range main.Wires {
		switch w.Class {
		case "Bus":
			if p := w.Points(); len(p) >= 2 {
				t.Buses = append(t.Buses, &Bus{Name: w.Params.Get("Name"), Wire: w, Points: p})
			}
		case "WireOrthogonal":
			p := w.Points()
			for i := 1; i < len(p); i++ {
				uf.join(node(p[i-1]), node(p[i]))
				segments = append(segments, [2]Point{p[i-1], p[i]})
				t.wires[p[i-1]] = append(t.wires[p[i-1]], wireStep{to: p[i]})
				t.wires[p[i]] = append(t.wires[p[i]], wireStep{to: p[i-1]})
			}
		case "TLine":
			if p := w.Points(); len(p) >= 2 && w.User != nil {
				_, row := w.User.Split()
				t.Lines = append(t.Lines, &Line{
					Name: w.User.Params.Get("Name"), Wrapper: w.User, Row: c.Definition(row), Vertices: p, Key: w.Key(),
					Ends: []Connection{{Name: "A", At: p[0]}, {Name: "B", At: p[len(p)-1]}},
				})
			}
		}
	}

	for _, u := range main.Users {
		t.place(c, table, u)
	}
	// A module's port and its node inside are one point drawn twice.
	for _, l := range links {
		uf.join(node(l[0]), node(l[1]))
		t.wires[l[0]] = append(t.wires[l[0]], wireStep{to: l[1]})
		t.wires[l[1]] = append(t.wires[l[1]], wireStep{to: l[0]})
	}

	var signals []Point
	for _, comp := range t.Components {
		for _, p := range comp.Ports {
			node(p.At)
			if p.Signal {
				signals = append(signals, p.At)
			}
		}
	}
	for _, l := range t.Lines {
		for _, p := range l.Ends {
			node(p.At)
		}
	}

	// Signal wires are known before the bus rules, which they take no part in.
	signal := map[int]bool{}
	for _, p := range signals {
		signal[uf.find(node(p))] = true
	}
	isSignal := make([]bool, len(points))
	for i, p := range points {
		isSignal[i] = signal[uf.find(ids[p])]
	}

	busNode := make([]int, len(t.Buses))
	for i := range t.Buses {
		busNode[i] = uf.add()
	}
	for i, p := range points {
		if isSignal[i] {
			continue
		}
		for b, bus := range t.Buses {
			if onPath(p, bus.Points) {
				uf.join(ids[p], busNode[b])
			}
		}
	}
	for _, s := range segments {
		if isSignal[ids[s[0]]] {
			continue
		}
		for b, bus := range t.Buses {
			for i := 1; i < len(bus.Points); i++ {
				if crosses(s, [2]Point{bus.Points[i-1], bus.Points[i]}) {
					uf.join(ids[s[0]], busNode[b])
				}
			}
		}
	}
	for _, comp := range t.Components {
		if comp.PassThrough {
			a, b := comp.Ports[0].At, comp.Ports[1].At
			uf.join(ids[a], ids[b])
			t.wires[a] = append(t.wires[a], wireStep{to: b, meter: comp})
			t.wires[b] = append(t.wires[b], wireStep{to: a, meter: comp})
		}
	}

	t.number(uf, ids, busNode)
	t.taps()
	return t, nil
}

// place adds the main canvas component u as a component, line or module.
func (t *Topology) place(c *Case, table PortTable, u *User) {
	at := func(name string, x, y int, signal bool) Connection {
		o := Orient(Point{x, y}, u.Orient)
		return Connection{Name: name, At: Point{u.X + o.X, u.Y + o.Y}, Signal: signal}
	}
	lib, name := u.Split()
	if def := c.Definition(name); lib == c.Name && def != nil {
		var ports []Connection
		for _, p := range def.ElectricalPorts() {
			ports = append(ports, at(p.Name, p.X, p.Y, false))
		}
		if len(ports) == 0 {
			t.Modules = append(t.Modules, u)
			return
		}
		if l := moduleLine(c, table, def); l != nil && len(ports) == 2 {
			l.Module, l.Ends, l.Key = u, ports, u.Key()
			t.Lines = append(t.Lines, l)
			return
		}
		t.Components = append(t.Components, &Component{Kind: KindModule, User: u, Ports: ports})
		return
	}
	entry, ok := table[u.Defn]
	if !ok {
		t.Unknown[u.Defn]++
		t.Components = append(t.Components, &Component{Kind: KindUnknown, User: u})
		return
	}
	comp := &Component{Kind: KindLibrary, User: u, PassThrough: entry.PassThrough, Ground: entry.Ground}
	for _, n := range slices.Sorted(maps.Keys(entry.Ports)) {
		comp.Ports = append(comp.Ports, at(n, entry.Ports[n][0], entry.Ports[n][1], false))
	}
	for _, n := range slices.Sorted(maps.Keys(entry.Signals)) {
		comp.Ports = append(comp.Ports, at(n, entry.Signals[n][0], entry.Signals[n][1], true))
	}
	t.Components = append(t.Components, comp)
}

// moduleLine returns the line a module's canvas holds, without its ends: a TLine, or a coupled PI section.
func moduleLine(c *Case, table PortTable, def *Definition) *Line {
	// A module holding anything else besides is not a mere wrapper.
	if def.Canvas == nil || holdsEquipment(table, def.Canvas) {
		return nil
	}
	for _, w := range def.Canvas.Wires {
		if w.Class == "TLine" && w.User != nil {
			_, row := w.User.Split()
			return &Line{Name: w.User.Params.Get("Name"), Wrapper: w.User, Row: c.Definition(row)}
		}
	}
	for _, u := range def.Canvas.Users {
		lib, name := u.Split()
		inner := c.Definition(name)
		if lib != c.Name || inner == nil || len(inner.ElectricalPorts()) == 0 {
			continue
		}
		description := inner.Params.Get("Description")
		if strings.Contains(description, "Pi Section") && strings.Contains(description, "Transmission Line") {
			return &Line{Name: u.Params.Get("Name"), Wrapper: u, Row: inner, Coupled: true}
		}
	}
	return nil
}

// number gives every joined group its node id and fills the ports, buses and nets.
func (t *Topology) number(uf unionFind, ids map[Point]int, busNode []int) {
	nets := map[int]int{}
	net := func(id int) int {
		root := uf.find(id)
		n, ok := nets[root]
		if !ok {
			n = len(t.Nets) + 1
			nets[root] = n
			t.Nets = append(t.Nets, Net{ID: n})
		}
		return n
	}
	for i, bus := range t.Buses {
		bus.Net = net(busNode[i])
		t.Nets[bus.Net-1].Buses = append(t.Nets[bus.Net-1].Buses, i)
	}
	var equipment []*Connection
	assign := func(p *Connection, counts bool) {
		if p.Signal {
			p.SignalNet = uf.find(ids[p.At]) + 1
			return
		}
		p.Net = net(ids[p.At])
		if counts {
			t.Nets[p.Net-1].Equipment++
			equipment = append(equipment, p)
		}
	}
	for _, comp := range t.Components {
		for i := range comp.Ports {
			assign(&comp.Ports[i], !comp.PassThrough && !comp.Ground)
			if comp.Ground {
				t.Nets[comp.Ports[i].Net-1].Grounded = true
			}
		}
	}
	for _, l := range t.Lines {
		for i := range l.Ends {
			assign(&l.Ends[i], true)
		}
	}
	for _, p := range equipment {
		n := t.Nets[p.Net-1]
		p.Open = len(n.Buses) == 0 && !n.Grounded && n.Equipment < 2
	}
}

// onPath says p lies on one of the path's horizontal or vertical segments.
func onPath(p Point, path []Point) bool {
	for i := 1; i < len(path); i++ {
		a, b := path[i-1], path[i]
		if a.Y == b.Y && p.Y == a.Y && p.X >= min(a.X, b.X) && p.X <= max(a.X, b.X) {
			return true
		}
		if a.X == b.X && p.X == a.X && p.Y >= min(a.Y, b.Y) && p.Y <= max(a.Y, b.Y) {
			return true
		}
	}
	return false
}

// crosses says the wire segment w runs across the bus segment b.
func crosses(w, b [2]Point) bool {
	within := func(v, a, c int) bool { return v >= min(a, c) && v <= max(a, c) }
	if w[0].Y == w[1].Y && b[0].X == b[1].X {
		return within(b[0].X, w[0].X, w[1].X) && within(w[0].Y, b[0].Y, b[1].Y)
	}
	if w[0].X == w[1].X && b[0].Y == b[1].Y {
		return within(b[0].Y, w[0].Y, w[1].Y) && within(w[0].X, b[0].X, b[1].X)
	}
	return false
}

// NameConflict is a line whose name gives other bus numbers than the buses it is drawn between.
type NameConflict struct {
	Line                  *Line
	NameBuses, DrawnBuses [2]int
}

var (
	digits   = regexp.MustCompile(`\d+`)
	trailing = regexp.MustCompile(`\d+$`)
)

// NameConflicts returns the lines whose "…A_B…" name disagrees with the numbers of their end buses.
func (t *Topology) NameConflicts() []NameConflict {
	if t.conflicts != nil {
		return t.conflicts
	}
	out := []NameConflict{}
	for _, l := range t.Lines {
		named := digits.FindAllString(l.Name, 2)
		if len(named) != 2 || len(l.Ends) != 2 {
			continue
		}
		var drawn []int
		for _, end := range l.Ends {
			if buses := t.BusNames(end.Net); len(buses) == 1 {
				if n, err := strconv.Atoi(trailing.FindString(buses[0])); err == nil {
					drawn = append(drawn, n)
				}
			}
		}
		if len(drawn) != 2 {
			continue
		}
		a, _ := strconv.Atoi(named[0])
		b, _ := strconv.Atoi(named[1])
		if min(a, b) != min(drawn[0], drawn[1]) || max(a, b) != max(drawn[0], drawn[1]) {
			out = append(out, NameConflict{Line: l, NameBuses: [2]int{a, b}, DrawnBuses: [2]int{drawn[0], drawn[1]}})
		}
	}
	t.conflicts = out
	return out
}

// Tap is a constant block and the transformer it stands for. Connected says the block drives the transformer's tap
// input; otherwise it only stands beside the transformer, PSCAD ignores it and it must not be applied.
type Tap struct {
	Transformer, Const *Component
	Connected          bool
}

// taps pairs the constants with the tapped transformers: by their control net, else with the nearest one.
func (t *Topology) taps() {
	var tapped, consts []*Component
	for _, c := range t.Components {
		switch {
		case c.Port("Tap") != nil:
			tapped = append(tapped, c)
		case c.User.Defn == "master:const" && c.Port("Out") != nil:
			consts = append(consts, c)
		}
	}
	for _, k := range consts {
		out := k.Port("Out").SignalNet
		i := slices.IndexFunc(tapped, func(x *Component) bool {
			return x.User.Params.Get("Tap") != "0" && x.Port("Tap").SignalNet == out
		})
		if i >= 0 {
			t.Taps = append(t.Taps, Tap{Transformer: tapped[i], Const: k, Connected: true})
			continue
		}
		if len(tapped) == 0 {
			continue
		}
		distance := func(x *Component) int {
			return max(x.User.X-k.User.X, k.User.X-x.User.X) + max(x.User.Y-k.User.Y, k.User.Y-x.User.Y)
		}
		nearest := slices.MinFunc(tapped, func(a, b *Component) int { return distance(a) - distance(b) })
		t.Taps = append(t.Taps, Tap{Transformer: nearest, Const: k})
	}
}
