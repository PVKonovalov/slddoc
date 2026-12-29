// Package seriesreactor finds series reactors drawn to ground, where a shunt reactor was meant.
package seriesreactor

import (
	"github.com/PVKonovalov/slddoc/internal/cim"
	"github.com/PVKonovalov/slddoc/internal/model"
)

// Check returns the ids, in the diagram's order, of the reactors and choke coils with exactly one side leading only
// to ground. A side is everything reachable from a port without passing the reactor. It leads only to ground when
// that is grounds, ground switches, switching devices (in any position), current and voltage transformers, surge
// arresters and drawing helpers, joined by buswork, with a ground or a ground switch among them.
func Check(d *model.Diagram) []int {
	g := newGraph(d)
	var out []int
	for i := range d.Elements {
		e := &d.Elements[i]
		if (e.Class != model.ClassReactor && e.Class != model.ClassChokeCoil) || len(e.Ports) != 2 {
			continue
		}
		if g.onlyGround(e, e.Ports[0].Node) != g.onlyGround(e, e.Ports[1].Node) {
			out = append(out, e.ID)
		}
	}
	return out
}

// graph is a diagram's elements and connectors at each node; node 0 (no connection) holds none.
type graph struct {
	elements   map[int][]*model.Element
	connectors map[int][]*model.Connector
}

func newGraph(d *model.Diagram) graph {
	g := graph{elements: map[int][]*model.Element{}, connectors: map[int][]*model.Connector{}}
	for i := range d.Elements {
		e := &d.Elements[i]
		for _, p := range e.Ports {
			if p.Node != 0 {
				g.elements[p.Node] = append(g.elements[p.Node], e)
			}
		}
	}
	for i := range d.Connectors {
		c := &d.Connectors[i]
		g.connectors[c.From] = append(g.connectors[c.From], c)
		g.connectors[c.To] = append(g.connectors[c.To], c)
	}
	delete(g.connectors, 0)
	return g
}

// onlyGround reports whether the side of reactor starting at node leads only to ground.
func (g graph) onlyGround(reactor *model.Element, node int) bool {
	grounded := false
	seen := map[int]bool{0: true}
	var queue []int
	visit := func(n int) {
		if !seen[n] {
			seen[n] = true
			queue = append(queue, n)
		}
	}
	visit(node)
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		for _, c := range g.connectors[n] {
			if c.Kind != model.KindBusWork && c.Kind != model.KindBusbarWire {
				return false
			}
			visit(c.From)
			visit(c.To)
		}
		for _, e := range g.elements[n] {
			switch {
			case e == reactor:
			case isGround(e.Class):
				grounded = true
			case isPassed(e.Class):
				for _, p := range e.Ports {
					visit(p.Node)
				}
			default:
				return false
			}
		}
	}
	return grounded
}

func isGround(c model.Class) bool {
	return c == model.ClassGround || c == model.ClassGroundSwitch || c == model.ClassShortCircuiter
}

// isPassed reports whether a side goes on through an element of class c.
func isPassed(c model.Class) bool {
	switch c {
	case model.ClassBreaker, model.ClassPowerCircuitBreaker, model.ClassDisconnector, model.ClassLoadBreakSwitch,
		model.ClassSectionalizer, model.ClassShortCircuiterNoGround, model.ClassDisconnectorFuse,
		model.ClassKnifeSwitch, model.ClassKnifeSwitch3, model.ClassStarter, model.ClassFuse, model.ClassChassis,
		model.ClassHalfChassis, model.ClassCurrentTransformer, model.ClassVoltageTransformer, model.ClassSurgeArrester:
		return true
	}
	return cim.IsPassThrough(c)
}
