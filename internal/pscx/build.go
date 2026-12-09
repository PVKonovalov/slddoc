package pscx

import (
	"cmp"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/PVKonovalov/slddoc/internal/model"
	"github.com/PVKonovalov/slddoc/internal/render"
	"github.com/PVKonovalov/slddoc/internal/repair"
)

// Equipment kinds a library component can be imported as (Mapping.Kind).
const (
	AsTransformer = "transformer"
	AsSource      = "source"
	AsLoad        = "load"
	AsCapacitor   = "capacitor"
)

// Mapping says what a library component becomes: its kind, which decides how its parameters are read, and its symbol.
type Mapping struct {
	Kind  string `yaml:"kind"`
	Shape string `yaml:"shape"`
}

// Options is what Build needs from the editor.
type Options struct {
	Terminals map[string][]model.Point
	Classes   map[string]model.Class
	// Grid is the editor's grid step; one PSCAD grid cell (18 units) becomes one step.
	Grid    float64
	Mapping map[string]Mapping
	Answers Answers
}

// Result is an imported case.
type Result struct {
	Diagram  *model.Diagram
	Topology *Topology
	Report   Report
	// Imported counts the equipment, lines and buses made; Skipped the components left out, by definition.
	Imported Counts
	Skipped  map[string]int

	netKV map[int]float64
}

// Counts is what Build made.
type Counts struct {
	Elements, Connectors, Labels int
}

const (
	pscadGrid   = 18
	margin      = 4 // grid steps around the drawing
	busShape    = "24"
	sourceP     = "master:source3"
	sourceP2    = "master:source_3"
	labelSize   = 10
	projectDefn = "project"
)

type builder struct {
	c      *Case
	t      *Topology
	opt    Options
	d      *model.Diagram
	report Report
	res    *Result

	lastID         int
	minX, minY     int
	freq           float64
	netKV          map[int]float64
	voltages       map[float64]int
	busElements    []int // element index by bus
	nodeAt         map[model.Point]int
	pendingNet     map[int][]pendingPort // ports of nodes without a bus
	attached       map[*Component]bool   // meters, grounds and consts given to equipment
	componentIndex map[*Component]int    // element index of an imported component
	moved          map[*Line][]endMove
	lineID         map[*Line]int
}

type pendingPort struct {
	node int
	at   model.Point
}

// Build draws the case's main canvas as a diagram: PSCAD's layout, our symbols, the rebuilt connections, the
// electrical data converted as docs/PSCX_FORMAT.md §6 says, and every source parameter kept on its item.
func Build(c *Case, table PortTable, opt Options) (*Result, error) {
	t, err := Connect(c, table)
	if err != nil {
		return nil, err
	}
	if opt.Grid <= 0 {
		opt.Grid = 10
	}
	res := &Result{Topology: t, Skipped: map[string]int{}}
	b := &builder{c: c, t: t, opt: opt, res: res,
		d: &model.Diagram{Layers: []model.Layer{{ID: model.BaseLayer, Name: render.BaseLayerName}},
			SourceParams: &model.SourceParams{Source: "pscad"}},
		netKV: map[int]float64{}, voltages: map[float64]int{}, nodeAt: map[model.Point]int{},
		pendingNet: map[int][]pendingPort{}, attached: map[*Component]bool{}, componentIndex: map[*Component]int{},
		moved: map[*Line][]endMove{}, lineID: map[*Line]int{}}
	res.Diagram = b.d
	res.netKV = b.netKV
	b.mapping()
	b.bounds()
	b.frequency()
	b.follow()
	b.nodeVoltages()
	b.buses()
	for _, comp := range t.Components {
		b.component(comp)
	}
	for _, l := range t.Lines {
		b.line(l)
	}
	b.joinWithoutBus()
	b.joinBuses()
	b.notes()
	b.rest()
	b.warnTopology()
	b.d.LastID = b.lastID
	b.report.finish(b.d)
	res.Report = b.report
	res.Imported = Counts{Elements: len(b.d.Elements), Connectors: len(b.d.Connectors), Labels: len(b.d.Labels)}
	return res, nil
}

func (b *builder) take() int {
	b.lastID++
	return b.lastID
}

// mapping adds the answers' symbols for unknown components to the mapping.
func (b *builder) mapping() {
	if len(b.opt.Answers.Unknown) == 0 {
		return
	}
	merged := maps.Clone(b.opt.Mapping)
	if merged == nil {
		merged = map[string]Mapping{}
	}
	for defn, shape := range b.opt.Answers.Unknown {
		if _, known := b.opt.Mapping[defn]; shape != "" && (!known || b.opt.Mapping[defn].Kind == AsPlaced) {
			merged[defn] = Mapping{Kind: AsPlaced, Shape: shape}
		} else if shape == "" {
			delete(merged, defn)
		}
	}
	b.opt.Mapping = merged
}

func (b *builder) scale() int { return min(max(b.opt.Answers.Scale, 1), 3) }

// at is the diagram position of a PSCAD point.
func (b *builder) at(p Point) model.Point {
	scale := func(v int) float64 { return float64(v*b.scale()) * b.opt.Grid / pscadGrid }
	return model.Point{X: scale(p.X-b.minX) + margin*b.opt.Grid, Y: scale(p.Y-b.minY) + margin*b.opt.Grid}
}

func (b *builder) bounds() {
	lo, _ := extent(b.t.canvas)
	b.minX, b.minY = lo.X, lo.Y
	w, h := b.pageSize()
	b.d.Width, b.d.Height = math.Ceil(w), math.Ceil(h)
}

func (b *builder) pageSize() (width, height float64) {
	lo, hi := extent(b.t.canvas)
	b.minX, b.minY = lo.X, lo.Y
	end := b.at(hi)
	return end.X + margin*b.opt.Grid, end.Y + margin*b.opt.Grid
}

// frequency takes the case frequency its equipment states most often.
func (b *builder) frequency() {
	count := map[float64]int{}
	add := func(s string) {
		if q, err := ParseQuantity(s); err == nil {
			if v, err := q.In("Hz"); err == nil && v > 0 {
				count[v]++
			}
		}
	}
	for _, l := range b.t.Lines {
		add(l.Wrapper.Params.Get("Freq"))
	}
	for _, comp := range b.t.Components {
		switch comp.User.Defn {
		case sourceP:
			add(comp.User.Params.Get("F"))
		case sourceP2, "master:xfmr-3p2w":
			add(comp.User.Params.Get("f"))
		case "master:fixed_load":
			add(comp.User.Params.Get("FR"))
		}
	}
	for _, f := range slices.Sorted(maps.Keys(count)) {
		if count[f] > count[b.freq] {
			b.freq = f
		}
	}
	if len(count) > 1 {
		b.report.warn("the case states several frequencies; %s Hz is taken", model.FmtNum(b.freq))
	}
	if b.freq > 0 {
		f := b.freq
		b.d.Frequency = &f
	}
}

// nodeVoltages gives each node its voltage (kV): its bus's BaseKV, else the base of the lines on it, else the rating of
// its sources, else of its transformer windings — in that order, as a winding's rating may hold an off-nominal ratio.
func (b *builder) nodeVoltages() {
	var found [3]map[int]map[float64]int // by lines, sources, transformers
	for i := range found {
		found[i] = map[int]map[float64]int{}
	}
	add := func(tier, net int, s string) {
		q, err := ParseQuantity(s)
		if err != nil || net == 0 {
			return
		}
		if v, err := q.In("kV"); err == nil && v > 0 {
			if found[tier][net] == nil {
				found[tier][net] = map[float64]int{}
			}
			found[tier][net][v]++
		}
	}
	for _, comp := range b.t.Components {
		p := comp.User.Params
		switch comp.User.Defn {
		case "master:xfmr-3p2w":
			add(2, comp.Port("W1").Net, p.Get("V1"))
			add(2, comp.Port("W2").Net, p.Get("V2"))
		case sourceP:
			add(1, comp.Port("P").Net, p.Get("Vm"))
		case sourceP2:
			add(1, comp.Port("P").Net, p.Get("Vbase"))
		}
	}
	for _, l := range b.t.Lines {
		if base := lineBase(l); base != "" {
			for _, end := range l.Ends {
				add(0, end.Net, base)
			}
		}
	}
	for _, n := range b.t.Nets {
		for _, i := range n.Buses {
			if q, err := ParseQuantity(b.t.Buses[i].Wire.Params.Get("BaseKV")); err == nil && q.Value > 0 {
				b.netKV[n.ID] = q.Value
			}
		}
		i := slices.IndexFunc(found[:], func(tier map[int]map[float64]int) bool { return len(tier[n.ID]) > 0 })
		if b.netKV[n.ID] != 0 || i < 0 {
			continue
		}
		values := found[i][n.ID]
		var best float64
		for _, v := range slices.Sorted(maps.Keys(values)) {
			if values[v] > values[best] {
				best = v
			}
		}
		b.netKV[n.ID] = best
		if len(values) > 1 {
			b.report.warn("node of %s: its equipment is rated for several voltages; %s kV is taken",
				strings.Join(b.t.BusNames(n.ID), ", "), model.FmtNum(best))
		}
	}
	for _, key := range slices.Sorted(maps.Keys(b.opt.Answers.Voltages)) {
		i := slices.IndexFunc(b.t.Buses, func(bus *Bus) bool { return bus.Wire.Key() == key })
		if kv := b.opt.Answers.Voltages[key]; i < 0 || b.netKV[b.t.Buses[i].Net] != 0 || !(kv > 0) {
			b.report.warn("the voltage answered for %s is ignored: no such bus of unknown voltage", key)
		} else {
			b.netKV[b.t.Buses[i].Net] = kv
		}
	}
	for i, bus := range b.t.Buses {
		if b.netKV[bus.Net] == 0 {
			b.report.warn("bus %s (%d): no voltage found", bus.Name, i+1)
		}
	}
}

// voltage returns the id of the voltage class of the node, 0 when its voltage is unknown.
func (b *builder) voltage(net int) int {
	kv := b.netKV[net]
	if kv == 0 {
		return 0
	}
	id, ok := b.voltages[kv]
	if !ok {
		id = b.take()
		b.voltages[kv] = id
		b.d.VoltageClasses = append(b.d.VoltageClasses, model.VoltageClass{ID: id, Name: strconv.FormatFloat(kv, 'f', -1, 64) + " kV"})
	}
	return id
}

// node returns the diagram node at p, making one when there is none.
func (b *builder) node(p model.Point) int {
	id, ok := b.nodeAt[p]
	if !ok {
		id = b.take()
		b.nodeAt[p] = id
		b.d.Nodes = append(b.d.Nodes, model.Node{ID: id, X: p.X, Y: p.Y})
	}
	return id
}

// ownNode makes a node of its own at p, joined to nothing else that happens to be drawn there.
func (b *builder) ownNode(p model.Point) int {
	id := b.take()
	b.d.Nodes = append(b.d.Nodes, model.Node{ID: id, X: p.X, Y: p.Y})
	return id
}

func (b *builder) buses() {
	for _, bus := range b.t.Buses {
		pts := make([]model.Point, len(bus.Points))
		for i, p := range bus.Points {
			pts[i] = b.at(p)
		}
		e := model.Element{ID: b.take(), Class: model.ClassBusBarSection, Shape: busShape, Name: bus.Name, Layer: model.BaseLayer,
			Voltage: b.voltage(bus.Net), Points: pts, X: (pts[0].X + pts[len(pts)-1].X) / 2, Y: (pts[0].Y + pts[len(pts)-1].Y) / 2}
		item := b.report.item(e.ID, "bus", bus.Name)
		e.SourceParams = &model.SourceParams{Source: "pscad"}
		addSet(e.SourceParams, "item", "Bus", bus.Wire.Params)
		if q, err := ParseQuantity(bus.Wire.Params.Get("BaseKV")); err == nil && q.Value > 0 {
			item.mapped("item", "Bus", "BaseKV", "voltageClass", q.Value, false)
		}
		item.mapped("item", "Bus", "Name", "name", bus.Name, false)
		b.busElements = append(b.busElements, len(b.d.Elements))
		b.d.Elements = append(b.d.Elements, e)
		b.label(e.ID, bus.Name, model.Point{X: pts[0].X, Y: pts[0].Y - b.opt.Grid/2})
	}
}

func (b *builder) label(item int, text string, at model.Point) {
	if text == "" {
		return
	}
	b.d.Labels = append(b.d.Labels, model.Label{ID: b.take(), For: item, Layer: model.BaseLayer, X: at.X, Y: at.Y, Size: labelSize, Text: text})
}

// busNode returns the node at p on bus i, giving the busbar a port there.
func (b *builder) busNode(i int, p model.Point) int {
	id := b.node(p)
	e := &b.d.Elements[b.busElements[i]]
	if !slices.ContainsFunc(e.Ports, func(port model.Port) bool { return port.Node == id }) {
		e.Ports = append(e.Ports, model.Port{Name: strconv.Itoa(len(e.Ports) + 1), Node: id})
	}
	return id
}

// orthogonal returns the path through pts with corners wherever two points are not level; horizontalFirst says which
// way the first corner turns.
func orthogonal(pts []model.Point, horizontalFirst bool) []model.Point {
	out := []model.Point{pts[0]}
	for _, p := range pts[1:] {
		last := out[len(out)-1]
		if last.X != p.X && last.Y != p.Y {
			if horizontalFirst {
				out = append(out, model.Point{X: p.X, Y: last.Y})
			} else {
				out = append(out, model.Point{X: last.X, Y: p.Y})
			}
		}
		horizontalFirst = !horizontalFirst
		out = append(out, p)
	}
	return repair.SimplifyPath(out)
}

func (b *builder) connect(kind model.ConnectorKind, from, to int, pts []model.Point, net int) *model.Connector {
	id := b.take()
	b.d.Connectors = append(b.d.Connectors, model.Connector{ID: id, Kind: kind, Layer: model.BaseLayer,
		Voltage: b.voltage(net), From: from, To: to, Points: pts})
	return &b.d.Connectors[len(b.d.Connectors)-1]
}

// wireToBus joins an element's terminal (its node, at at) to the bus its PSCAD port reaches, returning the meters
// the wire passes.
func (b *builder) wireToBus(node int, at model.Point, port Connection, horizontal bool) []*Component {
	path, bus, meters, ok := b.t.pathToBus(port.At)
	if !ok {
		b.pendingNet[port.Net] = append(b.pendingNet[port.Net], pendingPort{node: node, at: at})
		return nil
	}
	pts := []model.Point{at}
	for _, p := range path[min(1, len(path)-1):] {
		pts = append(pts, b.at(p))
	}
	end := pts[len(pts)-1]
	to := b.busNode(bus, end)
	if to == node {
		return meters
	}
	pts = orthogonal(pts, horizontal)
	b.connect(model.KindBusWork, node, to, pts, port.Net)
	return meters
}

// place orients element e so its terminals face the given directions from its position as closely as they can.
func (b *builder) place(e *model.Element, targets []model.Point) {
	best, bestScore := 0, math.Inf(1)
	for _, orient := range []int{0, 90, 180, 270} {
		e.Orient = orient
		score := 0.0
		for i, p := range repair.SymbolTerminals(e, b.opt.Terminals) {
			if i < len(targets) {
				score += math.Hypot(p.X-targets[i].X, p.Y-targets[i].Y)
			}
		}
		if score < bestScore-1e-9 {
			best, bestScore = orient, score
		}
	}
	e.Orient = best
}

func (b *builder) component(comp *Component) {
	u := comp.User
	m, mapped := b.opt.Mapping[u.Defn]
	if !mapped || comp.Kind == KindModule || comp.Kind == KindUnknown && m.Kind != AsPlaced {
		return
	}
	if m.Kind == AsSource {
		m.Shape = cmp.Or(b.opt.Answers.Sources[u.Key()], b.opt.Answers.SourceShape, m.Shape)
	}
	e := model.Element{ID: b.take(), Class: b.opt.Classes[m.Shape], Shape: m.Shape, Name: u.Params.Get("Name"), Layer: model.BaseLayer,
		SourceParams: &model.SourceParams{Source: "pscad"}}
	addSet(e.SourceParams, "item", u.Defn, u.Params)
	item := b.report.item(e.ID, m.Kind, e.Name)
	if e.Name != "" {
		item.mapped("item", u.Defn, "Name", "name", e.Name, false)
	}

	var ports []Connection // PSCAD ports in our terminal order
	switch m.Kind {
	case AsTransformer:
		ports = connections(comp, "W1", "W2")
	case AsSource, AsLoad:
		ports = connections(comp, "P")
	case AsCapacitor:
		ports = b.capacitorPorts(comp)
	case AsPlaced:
		b.placed(&e, comp)
		return
	}
	if len(ports) == 0 {
		b.report.warn("%s at %v: no port to connect", u.Defn, Point{u.X, u.Y})
		return
	}

	// A one-terminal symbol stands with its terminal on the PSCAD port, its body toward the component's origin;
	// the others stand midway between their ports.
	switch m.Kind {
	case AsSource, AsLoad:
		p, origin := b.at(ports[0].At), b.at(Point{u.X, u.Y})
		e.X, e.Y = p.X, p.Y
		dx, dy := p.X-origin.X, p.Y-origin.Y
		switch {
		case math.Abs(dy) >= math.Abs(dx) && dy <= 0:
			e.Orient = 0 // the symbols hang below their terminal
		case math.Abs(dy) >= math.Abs(dx):
			e.Orient = 180
		case dx > 0:
			e.Orient = 90
		default:
			e.Orient = 270
		}
	default:
		var ends []string
		if m.Kind == AsCapacitor {
			ends = []string{"A", "B"}
		} else {
			ends = []string{"W1", "W2"}
		}
		a, c := b.at(comp.Port(ends[0]).At), b.at(comp.Port(ends[1]).At)
		e.X, e.Y = (a.X+c.X)/2, (a.Y+c.Y)/2
		targets := []model.Point{a, c}
		if m.Kind == AsTransformer {
			e.Scale = []int{-2, 0, 1}[b.scale()-1] // the symbol spans what PSCAD's does
			e.Windings = []model.TransformerWinding{{}, {}}
		} else if ports[0].Name == "B" {
			targets = []model.Point{c, a}
		}
		b.place(&e, targets)
	}

	e.Voltage = b.voltage(ports[0].Net)
	terminals := repair.SymbolTerminals(&e, b.opt.Terminals)
	var meters []*Component
	for i, terminal := range terminals {
		p := repair.RoundPt(terminal)
		node := b.ownNode(p)
		e.Ports = append(e.Ports, model.Port{Name: strconv.Itoa(i + 1), Node: node})
		if i >= len(ports) {
			continue
		}
		horizontal := math.Abs(p.X-e.X) > math.Abs(p.Y-e.Y)
		meters = append(meters, b.wireToBus(node, p, ports[i], horizontal)...)
	}

	switch m.Kind {
	case AsTransformer:
		b.transformer(&e, comp, item)
	case AsSource:
		b.source(&e, comp, item)
	case AsLoad:
		b.load(&e, comp, item)
	case AsCapacitor:
		b.capacitor(&e, comp, ports[0].Net, item)
	}
	for _, meter := range meters {
		if !b.attached[meter] {
			b.attached[meter] = true
			addSet(e.SourceParams, "attached", meter.User.Defn, meter.User.Params)
		}
	}
	b.attachGrounds(&e, comp)
	b.componentIndex[comp] = len(b.d.Elements)
	b.d.Elements = append(b.d.Elements, e)
	b.label(e.ID, e.Name, model.Point{X: e.X + b.opt.Grid, Y: e.Y - 2*b.opt.Grid})
}

// placed draws a component by its symbol alone, connected to nothing: its ports are not known to mean anything.
func (b *builder) placed(e *model.Element, comp *Component) {
	at := b.at(Point{comp.User.X, comp.User.Y})
	e.X, e.Y, e.Orient = at.X, at.Y, comp.User.Orient%4*90
	for i, terminal := range repair.SymbolTerminals(e, b.opt.Terminals) {
		e.Ports = append(e.Ports, model.Port{Name: strconv.Itoa(i + 1), Node: b.ownNode(repair.RoundPt(terminal))})
	}
	b.report.warn("%s at %v is placed unconnected; connect it by hand", comp.User.Defn, Point{comp.User.X, comp.User.Y})
	b.componentIndex[comp] = len(b.d.Elements)
	b.d.Elements = append(b.d.Elements, *e)
	b.label(e.ID, e.Name, model.Point{X: e.X + b.opt.Grid, Y: e.Y - 2*b.opt.Grid})
}

func connections(comp *Component, names ...string) []Connection {
	var out []Connection
	for _, n := range names {
		if p := comp.Port(n); p != nil {
			out = append(out, *p)
		}
	}
	return out
}

// capacitorPorts is the capacitor's port on the network, and the other one when that is not grounded or open.
func (b *builder) capacitorPorts(comp *Component) []Connection {
	ports := connections(comp, "A", "B")
	live := func(p Connection) bool { return !p.Open && !b.t.Nets[p.Net-1].Grounded }
	slices.SortStableFunc(ports, func(x, y Connection) int {
		switch {
		case live(x) == live(y):
			return 0
		case live(x):
			return -1
		}
		return 1
	})
	if len(ports) == 2 && !live(ports[1]) {
		return ports[:1]
	}
	return ports
}

// attachGrounds keeps the grounds on the component's ports with it.
func (b *builder) attachGrounds(e *model.Element, comp *Component) {
	for _, g := range b.t.Components {
		if !g.Ground || b.attached[g] {
			continue
		}
		if slices.ContainsFunc(comp.Ports, func(p Connection) bool { return !p.Signal && p.Net == g.Ports[0].Net }) {
			b.attached[g] = true
			addSet(e.SourceParams, "attached", g.User.Defn, g.User.Params)
		}
	}
}

// joinWithoutBus wires together the ports of each node that has no bus.
func (b *builder) joinWithoutBus() {
	for _, net := range slices.Sorted(maps.Keys(b.pendingNet)) {
		ports := b.pendingNet[net]
		for _, p := range ports[1:] {
			pts := orthogonal([]model.Point{ports[0].at, p.at}, true)
			if len(pts) >= 2 {
				b.connect(model.KindBusWork, ports[0].node, p.node, pts, net)
			}
		}
	}
}

// joinBuses wires together the buses a node holds more than one of.
func (b *builder) joinBuses() {
	for _, n := range b.t.Nets {
		for _, i := range n.Buses[min(1, len(n.Buses)):] {
			from, to := b.t.Buses[n.Buses[0]].Points[0], b.t.Buses[i].Points[0]
			path, _, ok := b.t.walk(from, func(_, at Point) (Point, bool) { return at, onPath(at, b.t.Buses[i].Points) })
			if !ok {
				path = []Point{from, to}
			}
			var pts []model.Point
			for _, p := range path {
				pts = append(pts, b.at(p))
			}
			pts = orthogonal(pts, true)
			if len(pts) >= 2 {
				b.connect(model.KindBusWork, b.busNode(n.Buses[0], pts[0]), b.busNode(i, pts[len(pts)-1]), pts, n.ID)
			}
		}
	}
}

func (b *builder) line(l *Line) {
	// The path runs from the first end's bus, along the drawing, to the second end's.
	var legs [2][]model.Point
	var nodes [2]int
	var meters []*Component
	for i, end := range l.Ends {
		if k := slices.IndexFunc(b.moved[l], func(m endMove) bool { return m.end == i }); k >= 0 {
			m := b.moved[l][k]
			legs[i] = b.movedLeg(l, m)
			nodes[i] = b.busNode(m.to, legs[i][len(legs[i])-1])
			continue
		}
		path, bus, through, ok := b.t.pathToBus(end.At)
		if !ok {
			p := b.at(end.At)
			legs[i], nodes[i] = []model.Point{p}, b.ownNode(p)
			b.pendingNet[end.Net] = append(b.pendingNet[end.Net], pendingPort{node: nodes[i], at: p})
			continue
		}
		meters = append(meters, through...)
		for _, p := range path {
			legs[i] = append(legs[i], b.at(p))
		}
		nodes[i] = b.busNode(bus, legs[i][len(legs[i])-1])
	}
	var pts []model.Point
	pts = append(pts, legs[0]...)
	slices.Reverse(pts)
	if len(l.Vertices) > 2 {
		for _, v := range l.Vertices[1 : len(l.Vertices)-1] {
			pts = append(pts, b.at(v))
		}
	}
	pts = append(pts, legs[1]...)
	pts = orthogonal(pts, true)
	c := b.connect(model.KindOverheadLine, nodes[0], nodes[1], pts, l.Ends[0].Net)
	c.Name = l.Name
	c.SourceParams = &model.SourceParams{Source: "pscad"}
	b.lineID[l] = c.ID
	b.recordMoves(c, l)
	b.lineData(c, l, b.report.item(c.ID, "line", l.Name))
	for _, meter := range meters {
		if !b.attached[meter] {
			b.attached[meter] = true
			addSet(c.SourceParams, "attached", meter.User.Defn, meter.User.Params)
		}
	}
}

// notes turns the main canvas's sticky notes into text labels.
func (b *builder) notes() {
	for _, s := range b.t.canvas.Stickies {
		at := b.at(Point{s.X, s.Y})
		sp := &model.SourceParams{Source: "pscad"}
		addSet(sp, "item", "Sticky", s.Params)
		item := b.report.item(b.lastID+1, "note", "")
		text := strings.TrimSpace(strings.ReplaceAll(s.Text, "\r\n", "\n"))
		if text == "" || b.opt.Answers.NoNotes {
			if text != "" {
				sp.Sets[0].Texts = []model.SourceText{{Name: "text", Text: s.Text}}
			}
			b.d.SourceParams.Sets = append(b.d.SourceParams.Sets, sp.Sets...)
			item.ID = 0
			continue
		}
		sp.Sets[0].Texts = []model.SourceText{{Name: "text", Text: s.Text}}
		b.d.Labels = append(b.d.Labels, model.Label{ID: b.take(), Layer: model.BaseLayer, X: at.X, Y: at.Y, Size: labelSize,
			Text: text, SourceParams: sp})
	}
}

// rest keeps on the diagram everything the case holds that no item took.
func (b *builder) rest() {
	sp := b.d.SourceParams
	addSet(sp, "project", projectDefn, Params{{"name", b.c.Name}, {"version", b.c.Version}, {"Target", b.c.Target}})
	addSet(sp, "settings", "Settings", b.c.Settings)
	for _, comp := range b.t.Components {
		if _, done := b.componentIndex[comp]; done || b.attached[comp] {
			continue
		}
		role := "unattached"
		if _, mapped := b.opt.Mapping[comp.User.Defn]; mapped || comp.Kind != KindLibrary {
			role = "skipped"
			b.res.Skipped[comp.User.Defn]++
		}
		addSet(sp, role, comp.User.Defn, comp.User.Params)
	}
	for _, u := range b.t.Modules {
		addSet(sp, "module", u.Defn, u.Params)
	}
	for _, m := range b.t.Flattened {
		addSet(sp, "module", m.User.Defn, m.User.Params)
		for _, n := range m.Nodes {
			addSet(sp, "module", n.Defn, n.Params)
		}
	}
	used := map[*Definition]bool{}
	for _, l := range b.t.Lines {
		used[l.Row] = true
	}
	for _, def := range b.c.Definitions {
		if def.Class == "RowDefn" && !used[def] {
			addDefinition(sp, "unused", def)
		}
		if def.Class == "UserCmpDefn" && def.Name != "Main" && def.Canvas != nil {
			for _, s := range def.Canvas.Stickies {
				addSet(sp, "note", def.Name, s.Params)
				sp.Sets[len(sp.Sets)-1].Texts = []model.SourceText{{Name: "text", Text: s.Text}}
			}
		}
	}
}

func (b *builder) warnTopology() {
	for _, def := range slices.Sorted(maps.Keys(b.t.Unknown)) {
		b.report.warn("%d component(s) of type %s are not known and were left out", b.t.Unknown[def], def)
	}
	for _, c := range b.t.NameConflicts() {
		if len(b.moved[c.Line]) > 0 {
			continue
		}
		b.report.warn("line %s is drawn between buses %d and %d, not as its name says; the drawing is kept",
			c.Line.Name, c.DrawnBuses[0], c.DrawnBuses[1])
	}
	element := func(comp *Component) int {
		if i, ok := b.componentIndex[comp]; ok {
			return b.d.Elements[i].ID
		}
		return 0
	}
	for _, comp := range b.t.Components {
		for _, p := range comp.Ports {
			// A capacitor's open side is its grounded star point.
			if p.Open && comp.User.Defn == "master:capacitor" && slices.ContainsFunc(comp.Ports, func(o Connection) bool { return !o.Open }) {
				b.report.info("capacitor at %v: its open side %s is taken as grounded", Point{comp.User.X, comp.User.Y}, p.Name)
				continue
			}
			if p.Open && !comp.PassThrough && !comp.Ground {
				b.report.openEnd(element(comp), "%s %s at %v, port %s", comp.User.Defn,
					cmp.Or(comp.User.Params.Get("Name"), "(unnamed)"), Point{comp.User.X, comp.User.Y}, p.Name)
			}
		}
	}
	for _, l := range b.t.Lines {
		for _, p := range l.Ends {
			if p.Open {
				b.report.openEnd(b.lineID[l], "line %s, end %s", l.Name, p.Name)
			}
		}
	}
	for _, tap := range b.t.Taps {
		if !tap.Connected {
			b.report.openEnd(element(tap.Transformer), "constant %s at %v touches no tap input and was not applied (beside the transformer between %s and %s)",
				tap.Const.User.Params.Get("Value"), Point{tap.Const.User.X, tap.Const.User.Y},
				strings.Join(b.t.BusNames(tap.Transformer.Port("W1").Net), ","), strings.Join(b.t.BusNames(tap.Transformer.Port("W2").Net), ","))
		}
	}
	if n := len(b.t.Flattened); n > 0 {
		b.report.info("%d module(s) were flattened, each drawn in a block of its own to the right", n)
		b.report.info("assumption: a module's inner xnode connects at its own position")
	}
	if n := len(b.t.Modules); n > 0 {
		b.report.info("%d module(s) without connections were not drawn", n)
	}
}

func addSet(sp *model.SourceParams, role, defn string, params Params) {
	set := model.ParamSet{Role: role, Defn: defn}
	for _, p := range params {
		value, unit := model.SplitUnit(p.Value)
		set.Params = append(set.Params, model.SourceParam{Name: p.Name, Value: value, Unit: unit})
	}
	sp.Sets = append(sp.Sets, set)
}

// addDefinition keeps a local definition's data: its parameters, its components' and its scripts.
func addDefinition(sp *model.SourceParams, role string, def *Definition) {
	addSet(sp, role, def.Name, def.Params)
	for _, s := range def.Scripts {
		set := &sp.Sets[len(sp.Sets)-1]
		set.Texts = append(set.Texts, model.SourceText{Name: s.Name, Text: s.Text})
	}
	if def.Canvas != nil {
		for _, u := range def.Canvas.Users {
			addSet(sp, role, u.Defn, u.Params)
		}
	}
}
