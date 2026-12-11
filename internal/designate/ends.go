package designate

import (
	"slices"

	"github.com/PVKonovalov/slddoc/internal/model"
)

// DefaultEndClasses are the element classes a connection exists for; lines are connectors and always count. A voltage
// transformer belongs to the connection it hangs on and is an end only when the part has no other end (a busbar VT
// connection), however many VTs it holds.
var DefaultEndClasses = []model.Class{
	model.ClassPowerTransformer, model.ClassBooster, model.ClassGenerator, model.ClassSynchronousCompensator,
	model.ClassSynchronousMotor, model.ClassNetworkInfeed, model.ClassLoad, model.ClassCapacitorBank,
	model.ClassCapacitor, model.ClassReactorShunt, model.ClassStaticVarCompensator, model.ClassVoltageTransformer,
}

func endClassSet(classes []model.Class) map[model.Class]bool {
	if classes == nil {
		classes = DefaultEndClasses
	}
	set := make(map[model.Class]bool, len(classes))
	for _, c := range classes {
		set[c] = true
	}
	return set
}

// ownerOfEnds tells, per element of p, which connection end (index into p.ends) owns it: the elements only on that end's
// own branch, between the end and the first junction another end's path joins. Elements that serve several ends (a
// shared run, the middle breaker of a breaker-and-a-half diameter) or reach none have no owner and are not in the map.
func (x *designator) ownerOfEnds(p *part) map[int]int {
	nodeEnds := map[int][]int{}
	endElement := map[int]int{}
	for i, end := range p.ends {
		for _, n := range end.nodes {
			nodeEnds[n] = append(nodeEnds[n], i)
		}
		if end.element != 0 {
			endElement[end.element] = i
		}
	}
	// A node several ends' walks reach is a junction; the second walk stops there, so an end's own branch stays its own.
	junction := map[int]bool{}
	visits := map[int]int{}
	x.walkEnds(p, nodeEnds, endElement, func(i, n int) bool { visits[n]++; return false }, nil)
	for n, c := range visits {
		junction[n] = c >= 2
	}
	count := map[int]int{}
	last := map[int]int{}
	x.walkEnds(p, nodeEnds, endElement, func(i, n int) bool {
		return junction[n] && !slices.Contains(p.ends[i].nodes, n)
	}, func(i, id int) { count[id]++; last[id] = i })
	owner := map[int]int{}
	for id, c := range count {
		if c == 1 {
			owner[id] = last[id]
		}
	}
	for id, i := range endElement {
		owner[id] = i
	}
	return owner
}

// walkEnds goes out from every end of p, stopping at busbars, at nodes another end hangs on, at the other ends
// themselves and where stop(end, node) says; visit is called for each node reached and element reached once per end.
func (x *designator) walkEnds(p *part, nodeEnds map[int][]int, endElement map[int]int, stop func(end, node int) bool, element func(end, id int)) {
	for i, end := range p.ends {
		seenNode := map[int]bool{}
		seenElement := map[int]bool{}
		queue := slices.Clone(end.nodes)
		for len(queue) > 0 {
			n := queue[0]
			queue = queue[1:]
			if seenNode[n] || len(x.g.busbarAt[n]) > 0 {
				continue
			}
			seenNode[n] = true
			if stop(i, n) {
				continue
			}
			if !slices.Contains(end.nodes, n) && slices.ContainsFunc(nodeEnds[n], func(j int) bool { return j != i }) {
				continue
			}
			for _, w := range x.g.wires[n] {
				if !w.line {
					queue = append(queue, w.other)
				}
			}
			for _, e := range x.g.at[n] {
				if e.ID == end.element || e.Class == model.ClassBusBarSection || seenElement[e.ID] {
					continue
				}
				seenElement[e.ID] = true
				if element != nil {
					element(i, e.ID)
				}
				if _, isEnd := endElement[e.ID]; isEnd {
					continue
				}
				for _, port := range e.Ports {
					queue = append(queue, port.Node)
				}
			}
		}
	}
}
