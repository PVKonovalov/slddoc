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
// own branch. Seen from the busbars, an element serves the ends beyond it (reached going strictly away from the
// busbars); when that is one end the element is its, when several (a shared run, the middle breaker of a
// breaker-and-a-half diameter) it has no owner and is not in the map. An end element is always its own.
func (x *designator) ownerOfEnds(p *part) map[int]int {
	endsAt := map[int][]int{}
	owner := map[int]int{}
	isEnd := map[int]bool{}
	for i, end := range p.ends {
		for _, n := range end.nodes {
			endsAt[n] = append(endsAt[n], i)
		}
		if end.element != 0 {
			owner[end.element] = i
			isEnd[end.element] = true
		}
	}
	away := x.distanceFromBusbars(isEnd)
	beyond := map[int][]int{}
	var ends func(n int) []int
	ends = func(n int) []int {
		if r, ok := beyond[n]; ok {
			return r
		}
		beyond[n] = nil
		set := slices.Clone(endsAt[n])
		next := func(m int) {
			if d, ok := away[m]; ok && d > away[n] {
				for _, i := range ends(m) {
					if !slices.Contains(set, i) {
						set = append(set, i)
					}
				}
			}
		}
		for _, w := range x.g.wires[n] {
			if !w.line {
				next(w.other)
			}
		}
		for _, e := range x.g.at[n] {
			if e.Class == model.ClassBusBarSection || isEnd[e.ID] {
				continue
			}
			for _, port := range e.Ports {
				next(port.Node)
			}
		}
		beyond[n] = set
		return set
	}
	for _, id := range p.elements {
		if isEnd[id] {
			continue
		}
		e := x.g.elements[id]
		far := -1
		var served []int
		for _, port := range e.Ports {
			d, ok := away[port.Node]
			if !ok || d < far {
				continue
			}
			if d > far {
				far, served = d, nil
			}
			for _, i := range ends(port.Node) {
				if !slices.Contains(served, i) {
					served = append(served, i)
				}
			}
		}
		if len(served) == 1 {
			owner[id] = served[0]
		}
	}
	return owner
}

// distanceFromBusbars gives every node reachable from a busbar connection point without passing a busbar, a line or
// one of the skipped (end) elements its number of steps from the busbars.
func (x *designator) distanceFromBusbars(skip map[int]bool) map[int]int {
	dist := map[int]int{}
	var queue []int
	for n, ids := range x.g.busbarAt {
		if len(ids) > 0 {
			dist[n] = 0
			queue = append(queue, n)
		}
	}
	slices.Sort(queue)
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		visit := func(m int) {
			if _, ok := dist[m]; !ok {
				dist[m] = dist[n] + 1
				queue = append(queue, m)
			}
		}
		for _, w := range x.g.wires[n] {
			if !w.line {
				visit(w.other)
			}
		}
		for _, e := range x.g.at[n] {
			if e.Class == model.ClassBusBarSection || skip[e.ID] {
				continue
			}
			for _, port := range e.Ports {
				visit(port.Node)
			}
		}
	}
	return dist
}
