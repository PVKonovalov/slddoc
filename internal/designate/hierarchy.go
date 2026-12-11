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
// replace), the elements that get a function, the equipment in no voltage level, the elements the topology can't
// place (left unassigned) and where the proposal differs from the functions already saved.
type Hierarchy struct {
	Functions   []model.Function `json:"functions"`
	Assign      []Assignment     `json:"assign"`
	Unplaced    []int            `json:"unplaced"`
	Decisions   []Decision       `json:"decisions,omitempty"`
	Differences []Difference     `json:"differences,omitempty"`
}

// BuildHierarchy works out d's voltage levels, busbar systems and connections from its topology and the types of its
// elements. It never gives or changes an element name or label, and never moves an element that already has a
// function: it creates what is missing, assigns the elements without a function (not the undecided ones, and not
// pinned ones, which have one) and fills the empty names of functions from their end elements. d is not changed.
func BuildHierarchy(d *model.Diagram, opt Options) Hierarchy {
	x := newDesignator(d, opt, true)
	in := func(int) bool { return true }
	x.matchLevels()
	x.matchUnits()
	decisions := x.decisions(in)
	undecided := map[int]bool{}
	for _, dec := range decisions {
		undecided[dec.Element] = true
	}
	var unplaced []int
	for i := range x.d.Elements {
		e := &x.d.Elements[i]
		if x.code(e) == "" || x.fn(e.Function) != nil || undecided[e.ID] {
			continue
		}
		if u := x.unitOf[e.ID]; u == nil || x.levels[u.comp] == nil {
			unplaced = append(unplaced, e.ID)
			continue
		} else {
			u.needed = true
		}
	}
	x.numberLevels()
	x.numberUnits()
	h := Hierarchy{Unplaced: unplaced, Decisions: decisions}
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
		if undecided[e.ID] {
			settled[e.ID] = 0
			continue
		}
		if u != nil && u.fn != 0 {
			settled[e.ID] = u.fn
			h.Assign = append(h.Assign, Assignment{Element: e.ID, Function: u.fn})
		}
	}
	for _, m := range x.levelMembers(settled, in) {
		h.Assign = append(h.Assign, Assignment{Element: m.Element, Function: m.Function})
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

// endName is the name of the first named end of p: a transformer, a line, or an element of an end class.
func (x *designator) endName(p *part) string {
	for _, end := range p.ends {
		name := ""
		switch {
		case end.element != 0:
			name = x.elementName(end.element)
		case end.connector != 0:
			if c := x.g.conns[end.connector]; c != nil {
				name = strings.TrimSpace(c.Name)
			}
		}
		if name != "" {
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
