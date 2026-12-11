package designate

import (
	"slices"

	"github.com/PVKonovalov/slddoc/internal/model"
)

// DecisionReason tells why the topology can't place an element in one connection.
type DecisionReason string

const (
	// DecisionMultipleEnds: the element's part holds more than one connection end.
	DecisionMultipleEnds DecisionReason = "multipleEnds"
	// DecisionSharedBetweenEnds: the element lies between two connection ends and serves both (the middle breaker of a
	// breaker-and-a-half diameter, a breaker in a ring).
	DecisionSharedBetweenEnds DecisionReason = "sharedBetweenEnds"
)

// Decision is an element whose connection the user has to choose. Group numbers the part the element is in, so the
// whole part can be assigned at once; Ends is the number of connection ends in it; Candidates are the connections
// other elements of the part already belong to, those pinned by hand first; Pinned are those of pinned elements only.
type Decision struct {
	Element    int            `json:"element"`
	Reason     DecisionReason `json:"reason"`
	Group      int            `json:"group"`
	Ends       int            `json:"ends"`
	Candidates []int          `json:"candidates,omitempty"`
	Pinned     []int          `json:"pinned,omitempty"`
}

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

// decisions lists the designatable, unpinned elements in scope of every part with two or more connection ends.
func (x *designator) decisions(in func(int) bool) []Decision {
	var out []Decision
	group := 0
	for _, p := range x.parts {
		if len(p.ends) < 2 || p.unit != nil && p.unit.isolated {
			continue
		}
		group++
		reached := x.reachedByEnds(p)
		pinned, candidates := x.candidates(p)
		for _, id := range p.elements {
			e := x.g.elements[id]
			if x.code(e) == "" || !in(id) || e.Pinned {
				continue
			}
			reason := DecisionMultipleEnds
			if reached[id] >= 2 {
				reason = DecisionSharedBetweenEnds
			}
			out = append(out, Decision{Element: id, Reason: reason, Group: group, Ends: len(p.ends), Candidates: ownFirst(candidates, e.Function), Pinned: pinned})
		}
	}
	return out
}

// ownFirst returns candidates with the element's own connection (what it is now) first.
func ownFirst(candidates []int, own int) []int {
	if own == 0 || !slices.Contains(candidates, own) {
		return candidates
	}
	return append([]int{own}, slices.DeleteFunc(slices.Clone(candidates), func(f int) bool { return f == own })...)
}

// candidates returns the connections of p's pinned elements, and all the connections its elements belong to (the
// pinned ones first).
func (x *designator) candidates(p *part) (pinned, all []int) {
	var other []int
	add := func(list *[]int, id int) {
		if f := x.fn(id); f != nil && f.Kind != model.FunctionVoltageLevel && f.Kind != model.FunctionBusbar &&
			!slices.Contains(pinned, id) && !slices.Contains(other, id) {
			*list = append(*list, id)
		}
	}
	for _, id := range p.elements {
		if e := x.g.elements[id]; e.Pinned {
			add(&pinned, e.Function)
		}
	}
	for _, id := range p.elements {
		add(&other, x.g.elements[id].Function)
	}
	return pinned, append(slices.Clone(pinned), other...)
}

// reachedByEnds counts, per element of p, how many connection ends reach it going out from the end and stopping at
// busbars, at nodes another end hangs on, and at the other ends themselves.
func (x *designator) reachedByEnds(p *part) map[int]int {
	nodeEnds := map[int][]int{}
	endElement := map[int]bool{}
	for i, end := range p.ends {
		for _, n := range end.nodes {
			nodeEnds[n] = append(nodeEnds[n], i)
		}
		if end.element != 0 {
			endElement[end.element] = true
		}
	}
	count := map[int]int{}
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
				count[e.ID]++
				if endElement[e.ID] {
					continue
				}
				for _, port := range e.Ports {
					queue = append(queue, port.Node)
				}
			}
		}
	}
	return count
}
