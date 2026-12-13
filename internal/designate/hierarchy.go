package designate

import (
	"fmt"
	"strings"

	"github.com/PVKonovalov/slddoc/internal/model"
)

// Assignment puts an element in a function.
type Assignment struct {
	Element  int `json:"element"`
	Function int `json:"function"`
}

// Difference is an element whose saved function differs from the proposed one (a negative Proposed is a function the
// build would create); nothing is changed for it.
type Difference struct {
	Element  int `json:"element"`
	Saved    int `json:"saved"`
	Proposed int `json:"proposed"`
}

// Hierarchy is BuildHierarchy's result: the whole function list (new functions have negative ids, for the caller to
// replace), the elements that get a function, the unassigned pool (Pool: the elements in a voltage level that belong to
// no connection, a shared run, a diameter's middle breaker, or a pinned element the user left in no connection;
// Unplaced: the same in no voltage level) and where the proposal differs from the functions already saved.
type Hierarchy struct {
	Functions   []model.Function `json:"functions"`
	Assign      []Assignment     `json:"assign"`
	Pool        []Assignment     `json:"pool"`
	Unplaced    []int            `json:"unplaced"`
	Differences []Difference     `json:"differences,omitempty"`
}

// helperClasses are the drawing helpers (junction and connection points, grounds, chassis, connectors): they follow the
// connection they lie in but never make one.
var helperClasses = map[model.Class]bool{
	model.ClassJunctionPoint: true, model.ClassNonIntersection: true, model.ClassFork: true, model.ClassGround: true,
	model.ClassChassis: true, model.ClassHalfChassis: true, model.ClassCableConnector: true, model.ClassCableJoint: true,
	model.ClassConnectorPoint: true, model.ClassConnectorArrow: true, model.ClassTwoTerminalBox: true,
}

// BuildHierarchy works out d's voltage levels, busbar systems and connections from its topology and the types of its
// elements. It never gives or changes an element name or label, and never moves an element that already has a
// function or is pinned: it creates what is missing, assigns the elements without a function and fills the empty names
// of functions, saved ones too, from their end elements. An element only on one connection end's own branch belongs to that end;
// the elements that serve several ends stay in the pool. d is not changed.
func BuildHierarchy(d *model.Diagram, opt Options) Hierarchy {
	x := newDesignator(d, opt, true)
	in := func(int) bool { return true }
	x.matchLevels()
	x.matchUnits()
	for i := range x.d.Elements {
		e := &x.d.Elements[i]
		if x.code(e) == "" || x.fn(e.Function) != nil || e.Pinned || helperClasses[e.Class] {
			continue
		}
		if u := x.unitOf[e.ID]; u != nil && x.levels[u.comp] != nil {
			u.needed = true
		}
	}
	x.numberLevels()
	x.numberUnits()
	h := Hierarchy{}
	settled := map[int]int{}
	for i := range x.d.Elements {
		e := &x.d.Elements[i]
		if x.code(e) == "" {
			continue
		}
		u := x.unitOf[e.ID]
		if x.fn(e.Function) != nil {
			settled[e.ID] = e.Function
			if u != nil && u.fn != 0 && u.fn != e.Function && !e.Pinned {
				h.Differences = append(h.Differences, Difference{Element: e.ID, Saved: e.Function, Proposed: u.fn})
			}
			continue
		}
		if e.Pinned {
			continue
		}
		if u != nil && u.fn != 0 {
			settled[e.ID] = u.fn
			h.Assign = append(h.Assign, Assignment{Element: e.ID, Function: u.fn})
		}
	}
	inLevel := map[int]bool{}
	for _, m := range x.levelMembers(settled, in, true) {
		h.Pool = append(h.Pool, Assignment{Element: m.Element, Function: m.Function})
		inLevel[m.Element] = true
	}
	for i := range x.d.Elements {
		e := &x.d.Elements[i]
		if _, ok := settled[e.ID]; !ok && x.code(e) != "" && !inLevel[e.ID] {
			h.Unplaced = append(h.Unplaced, e.ID)
		}
	}
	x.fillNames()
	h.Functions = x.fs
	return h
}

func (x *designator) elementName(id int) string {
	if e := x.g.elements[id]; e != nil {
		return strings.TrimSpace(e.Name)
	}
	return ""
}

// endRefName is the name of a connection end: its transformer, element or line.
func (x *designator) endRefName(end endRef) string {
	switch {
	case end.element != 0:
		return x.elementName(end.element)
	case end.connector != 0:
		if c := x.g.conns[end.connector]; c != nil {
			return strings.TrimSpace(c.Name)
		}
	}
	return ""
}

// endName is the name of the first named end of p.
func (x *designator) endName(p *part) string {
	for _, end := range p.ends {
		if name := x.endRefName(end); name != "" {
			return name
		}
	}
	return ""
}

// fillNames gives the functions without a name one: a connection its end element's, a busbar system its busbar's, a
// voltage level its voltage class's, followed by its busbar's name when several levels share the class.
func (x *designator) fillNames() {
	set := func(id int, name string) {
		if f := x.fn(id); f != nil && f.Name == "" && name != "" {
			f.Name = name
		}
	}
	for _, p := range x.parts {
		if p.unit != nil && p.unit.fn != 0 {
			set(p.unit.fn, x.endName(p))
		}
	}
	for _, u := range x.units {
		set(u.fn, u.name)
		if u.fn != 0 && u.kind == model.FunctionBusbar && len(u.members) > 0 {
			set(u.fn, x.elementName(u.members[0]))
		}
	}
	classes := map[int]string{}
	for _, vc := range x.d.VoltageClasses {
		classes[vc.ID] = vc.Name
	}
	shared := map[int]int{}
	var levels []*level
	for _, l := range x.sortedLevels() {
		if l.fn != 0 {
			levels = append(levels, l)
			shared[l.voltage]++
		}
	}
	taken := map[string]bool{}
	for _, f := range x.fs {
		if f.Kind == model.FunctionVoltageLevel && f.Name != "" {
			taken[f.Name] = true
		}
	}
	for _, l := range levels {
		f := x.fn(l.fn)
		if f.Name != "" {
			continue
		}
		name := classes[l.voltage]
		if name == "" {
			continue
		}
		if shared[l.voltage] > 1 {
			if bus := x.levelBusbarName(l); bus != "" {
				name += " " + bus
			}
		}
		base := name
		for n := 2; taken[name]; n++ {
			name = fmt.Sprintf("%s #%d", base, n)
		}
		taken[name] = true
		f.Name = name
	}
	x.fillSavedNames(classes)
}

// fillSavedNames names the saved functions with elements that the topology did not match (their names stay empty after
// fillNames): a connection or busbar system after its first named end element or busbar section in reading order, a
// voltage level after its voltage class (and busbar like fillNames does). A function without elements, in it or in a
// connection of it, stays unnamed.
func (x *designator) fillSavedNames(classes map[int]string) {
	ends := endClassSet(x.opt.EndClasses)
	byFn := map[int][]*model.Element{}
	for i := range x.d.Elements {
		if e := &x.d.Elements[i]; e.Function != 0 {
			byFn[e.Function] = append(byFn[e.Function], e)
		}
	}
	firstNamed := func(es []*model.Element, ok func(*model.Element) bool) string {
		var named []*model.Element
		for _, e := range es {
			if ok(e) && strings.TrimSpace(e.Name) != "" {
				named = append(named, e)
			}
		}
		sortByReading(named, x.tol)
		if len(named) == 0 {
			return ""
		}
		return strings.TrimSpace(named[0].Name)
	}
	members := func(id int) []*model.Element {
		es := append([]*model.Element(nil), byFn[id]...)
		for i := range x.fs {
			if x.fs[i].Parent == id {
				es = append(es, byFn[x.fs[i].ID]...)
			}
		}
		return es
	}
	for i := range x.fs {
		f := &x.fs[i]
		if f.Name != "" || f.Kind == model.FunctionVoltageLevel {
			continue
		}
		es := byFn[f.ID]
		if f.Kind == model.FunctionBusbar {
			f.Name = firstNamed(es, func(e *model.Element) bool { return e.Class == model.ClassBusBarSection })
		} else {
			f.Name = firstNamed(es, func(e *model.Element) bool { return ends[e.Class] })
		}
	}
	shared := map[int]int{}
	taken := map[string]bool{}
	for i := range x.fs {
		if f := &x.fs[i]; f.Kind == model.FunctionVoltageLevel {
			shared[f.Voltage]++
			if f.Name != "" {
				taken[f.Name] = true
			}
		}
	}
	for i := range x.fs {
		f := &x.fs[i]
		if f.Name != "" || f.Kind != model.FunctionVoltageLevel || classes[f.Voltage] == "" {
			continue
		}
		es := members(f.ID)
		if len(es) == 0 {
			continue
		}
		name := classes[f.Voltage]
		if shared[f.Voltage] > 1 {
			if bus := firstNamed(es, func(e *model.Element) bool { return e.Class == model.ClassBusBarSection }); bus != "" {
				name += " " + bus
			}
		}
		base := name
		for n := 2; taken[name]; n++ {
			name = fmt.Sprintf("%s #%d", base, n)
		}
		taken[name] = true
		f.Name = name
	}
}

// levelBusbarName is the name of the first named busbar section of level l in reading order.
func (x *designator) levelBusbarName(l *level) string {
	var buses []*model.Element
	for i := range x.d.Elements {
		if e := &x.d.Elements[i]; e.Class == model.ClassBusBarSection && x.compOf(e) == l.comp {
			buses = append(buses, e)
		}
	}
	sortByReading(buses, x.tol)
	for _, e := range buses {
		if n := strings.TrimSpace(e.Name); n != "" {
			return n
		}
	}
	return ""
}
