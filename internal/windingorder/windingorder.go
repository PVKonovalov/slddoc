// Package windingorder checks that a transformer's windings are in CIM's end order, the highest voltage first, and
// puts them in it. The order of Element.Windings is the end number and the port number; where a winding is drawn is its
// Slot, so reordering moves only data and the picture and the topology stay as they were.
package windingorder

import (
	"slices"
	"strconv"

	"github.com/PVKonovalov/slddoc/internal/cim"
	"github.com/PVKonovalov/slddoc/internal/model"
)

// WindingVoltage is one winding of an Issue: its end number (1-based position) and voltage in kV, 0 when unknown.
type WindingVoltage struct {
	End int     `json:"end"`
	KV  float64 `json:"kv"`
}

// Issue is a transformer whose windings are not in descending voltage (Misordered), or whose voltages are not all
// known (Unknown), so it is left alone.
type Issue struct {
	Element  int              `json:"element"`
	Name     string           `json:"name,omitempty"`
	Windings []WindingVoltage `json:"windings"`
}

// Report is what Check found.
type Report struct {
	Misordered []Issue `json:"misordered"`
	Unknown    []Issue `json:"unknown"`
}

// voltages returns each winding's kV: its rated voltage when set, else the one its voltage class's name states; ok is
// false when any winding has neither.
func voltages(d *model.Diagram, e *model.Element) (kv []float64, ok bool) {
	names := map[int]string{}
	for _, vc := range d.VoltageClasses {
		names[vc.ID] = vc.Name
	}
	ok = true
	for _, w := range e.Windings {
		v := 0.0
		if w.RatedU != nil && *w.RatedU > 0 {
			v = *w.RatedU
		} else if n, found := cim.ParseVoltage(names[w.Voltage]); found {
			v = n
		}
		if v == 0 {
			ok = false
		}
		kv = append(kv, v)
	}
	return kv, ok
}

func issue(e *model.Element, kv []float64) Issue {
	is := Issue{Element: e.ID, Name: e.Name, Windings: []WindingVoltage{}}
	for i, v := range kv {
		is.Windings = append(is.Windings, WindingVoltage{End: i + 1, KV: v})
	}
	return is
}

// permutation returns the old position of each new end: the windings by descending kV, equal ones in their order.
func permutation(kv []float64) []int {
	p := make([]int, len(kv))
	for i := range p {
		p[i] = i
	}
	slices.SortStableFunc(p, func(a, b int) int {
		switch {
		case kv[a] > kv[b]:
			return -1
		case kv[a] < kv[b]:
			return 1
		}
		return 0
	})
	return p
}

func inOrder(p []int) bool {
	for i, v := range p {
		if i != v {
			return false
		}
	}
	return true
}

// Check lists the power transformers whose windings are not in descending voltage, and those whose voltages are not
// all known (never guessed, never reordered).
func Check(d *model.Diagram) Report {
	rep := Report{Misordered: []Issue{}, Unknown: []Issue{}}
	for i := range d.Elements {
		e := &d.Elements[i]
		if e.Class != model.ClassPowerTransformer || len(e.Windings) < 2 {
			continue
		}
		kv, ok := voltages(d, e)
		switch {
		case !ok:
			rep.Unknown = append(rep.Unknown, issue(e, kv))
		case !inOrder(permutation(kv)):
			rep.Misordered = append(rep.Misordered, issue(e, kv))
		}
	}
	return rep
}

// Reorder puts the windings of the transformers in ids (empty: every misordered one) in descending voltage and returns
// how many it changed; one with an unknown voltage is left as it is.
//
// Each winding moves with all its own data (voltage, scheme, grounding, tap changer, terminal side, ratings, mRID) and
// its Slot, and the port of its end moves with it (node and terminal mRID), so every wire stays on the same winding
// and every circle stays where it was drawn. The vector group clocks are re-referenced to the new end 1, which is 0:
// new clock = (old clock - old clock of the new end 1) mod 12.
func Reorder(d *model.Diagram, ids []int) int {
	n := 0
	for i := range d.Elements {
		e := &d.Elements[i]
		if e.Class != model.ClassPowerTransformer || len(e.Windings) < 2 || (len(ids) > 0 && !slices.Contains(ids, e.ID)) {
			continue
		}
		kv, ok := voltages(d, e)
		if !ok {
			continue
		}
		p := permutation(kv)
		if inOrder(p) {
			continue
		}
		reorder(e, p)
		n++
	}
	return n
}

func reorder(e *model.Element, p []int) {
	slots := model.WindingSlots(*e)
	old := slices.Clone(e.Windings)
	ports := slices.Clone(e.Ports)
	newSlots := make([]int, len(old))
	for n, o := range p {
		e.Windings[n] = old[o]
		newSlots[n] = slots[o]
		from, to := portIndex(ports, o+1), portIndex(e.Ports, n+1)
		if from >= 0 && to >= 0 {
			e.Ports[to].Node, e.Ports[to].MRID = ports[from].Node, ports[from].MRID
		}
	}
	model.SetWindingSlots(e, newSlots)

	if slices.ContainsFunc(old, func(w model.TransformerWinding) bool { return w.PhaseAngleClock != nil }) {
		clock := func(w model.TransformerWinding) int {
			if w.PhaseAngleClock == nil {
				return 0
			}
			return *w.PhaseAngleClock
		}
		base := clock(old[p[0]])
		for n, o := range p {
			c := ((clock(old[o])-base)%12 + 12) % 12
			e.Windings[n].PhaseAngleClock = &c
		}
	}
}

func portIndex(ports []model.Port, number int) int {
	return slices.IndexFunc(ports, func(p model.Port) bool { return p.Name == strconv.Itoa(number) })
}
