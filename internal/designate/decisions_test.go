package designate

import (
	"slices"
	"testing"

	"github.com/PVKonovalov/slddoc/internal/model"
)

func reasons(p Plan) map[int]DecisionReason {
	m := map[int]DecisionReason{}
	for _, d := range p.Decisions {
		m[d.Element] = d.Reason
	}
	return m
}

// diameter: a breaker-and-a-half diameter between two busbars, a line at each end of the middle breaker.
func diameter() (b *builder, qa1, qa2, qa3 int) {
	b = newBuilder()
	bus1 := b.busbar(0, 400, 100, 1, 100, 200)
	bus2 := b.busbar(0, 400, 300, 1, 100, 200)
	a, c := b.node(100, 160), b.node(200, 160)
	qa1 = b.element("41", 100, 130, 1, bus1[0], a)
	qa2 = b.element("41", 150, 160, 1, a, c)
	qa3 = b.element("41", 200, 230, 1, c, bus2[1])
	b.line(a, 1)
	b.line(c, 1)
	return
}

func TestDecisions_Diameter(t *testing.T) {
	b, qa1, qa2, qa3 := diameter()
	p := Designate(b.d, testOptions)
	got := reasons(p)
	if len(got) != 3 || got[qa2] != DecisionSharedBetweenEnds || got[qa1] != DecisionMultipleEnds || got[qa3] != DecisionMultipleEnds {
		t.Fatalf("decisions = %+v", p.Decisions)
	}
	if p.Decisions[0].Group != p.Decisions[1].Group || p.Decisions[0].Ends != 2 {
		t.Errorf("one part of two ends: %+v", p.Decisions)
	}
}

func TestDecisions_NoneForPlainFeeders(t *testing.T) {
	b, _ := substation()
	if p := Designate(b.d, testOptions); len(p.Decisions) != 0 {
		t.Errorf("single-end connections are no decision: %+v", p.Decisions)
	}
}

func TestDecisions_LineAndTransformer(t *testing.T) {
	b := newBuilder()
	bus := b.busbar(0, 400, 100, 1, 100)
	n := b.chain(bus[0], 100, 100, 1, "162", "41")
	b.line(n, 1)
	b.element("47", 100, 220, 0, n, b.node(100, 300))
	p := Designate(b.d, testOptions)
	if len(p.Decisions) != 2 || p.Decisions[0].Ends != 2 || p.Decisions[0].Group != p.Decisions[1].Group {
		t.Errorf("a line and a transformer on one part: %+v", p.Decisions)
	}
}

func TestDecisions_LoadAndLine(t *testing.T) {
	b := newBuilder()
	bus := b.busbar(0, 400, 100, 1, 100)
	n := b.chain(bus[0], 100, 100, 1, "162", "41")
	b.line(n, 1)
	b.element("330001", 100, 260, 1, n)
	if p := Designate(b.d, testOptions); len(p.Decisions) != 2 {
		t.Errorf("a load and a line on one part: %+v", p.Decisions)
	}
}

func TestDecisions_EndClassesAreConfigurable(t *testing.T) {
	b := newBuilder()
	bus := b.busbar(0, 400, 100, 1, 100)
	n := b.chain(bus[0], 100, 100, 1, "162", "41")
	b.line(n, 1)
	b.element("330001", 100, 260, 1, n)
	opt := testOptions
	opt.EndClasses = []model.Class{model.ClassGenerator}
	if p := Designate(b.d, opt); len(p.Decisions) != 0 {
		t.Errorf("a load is no end then: %+v", p.Decisions)
	}
}

func TestDecisions_PinnedSettlesItselfOnly(t *testing.T) {
	b, qa1, qa2, qa3 := diameter()
	b.d.Functions = []model.Function{{ID: 500, Kind: model.FunctionVoltageLevel, Code: "E", Number: 1}, {ID: 501, Parent: 500, Kind: model.FunctionOutgoingFeeder, Code: "H", Number: 1, Digits: 2}}
	for i := range b.d.Elements {
		if e := &b.d.Elements[i]; e.ID == qa1 {
			e.Function, e.Pinned = 501, true
		}
	}
	p := Designate(b.d, testOptions)
	got := reasons(p)
	if _, ok := got[qa1]; ok || len(got) != 2 || got[qa2] == "" || got[qa3] == "" {
		t.Fatalf("a pinned element is settled, its neighbours are not: %+v", p.Decisions)
	}
	for _, d := range p.Decisions {
		if !slices.Equal(d.Candidates, []int{501}) || !slices.Equal(d.Pinned, []int{501}) {
			t.Errorf("the pinned neighbour's connection is the candidate: %+v", d)
		}
	}
}

func TestDecisions_Scope(t *testing.T) {
	b, qa1, _, _ := diameter()
	opt := testOptions
	opt.Scope = []int{qa1}
	if p := Designate(b.d, opt); len(p.Decisions) != 1 || p.Decisions[0].Element != qa1 {
		t.Errorf("only elements in scope: %+v", p.Decisions)
	}
}

func TestDesignate_RenumberKeepsPinned(t *testing.T) {
	b, _ := substation()
	apply(b.d, Designate(b.d, testOptions))
	var moved *model.Element
	var from, to int
	for i := range b.d.Elements {
		e := &b.d.Elements[i]
		if e.Function == 0 || e.Class != model.ClassBreaker {
			continue
		}
		if moved == nil {
			moved, from = e, e.Function
		} else if e.Function != from && to == 0 {
			to = e.Function
		}
	}
	if moved == nil || to == 0 {
		t.Fatal("test diagram has no two connections with breakers")
	}
	moved.Function, moved.Pinned = to, true
	for i := range b.d.Functions {
		if f := &b.d.Functions[i]; f.ID == to {
			f.Pinned, f.Code = true, "Q"
		}
	}
	opt := testOptions
	opt.Renumber = true
	p := Designate(b.d, opt)
	for _, r := range p.Rows {
		if r.Element == moved.ID && r.Function != to {
			t.Errorf("a pinned element stays in its connection: %+v", r)
		}
	}
	found := false
	for _, f := range p.Functions {
		if f.ID == to {
			found = true
			if !f.Pinned || f.Code != "Q" {
				t.Errorf("a pinned connection keeps its pin and code: %+v", f)
			}
		}
	}
	if !found {
		t.Error("a pinned connection is never dropped")
	}
}

func TestDecisions_NotForPartsReachingNoBusbar(t *testing.T) {
	b, _ := substation()
	n := b.chain(b.node(900, 100), 900, 100, 1, "162", "41")
	b.line(n, 1)
	b.element("330001", 900, 260, 1, n)
	if p := Designate(b.d, testOptions); len(p.Decisions) != 0 {
		t.Errorf("a piece joined to no busbar is a repair matter, not a decision: %+v", p.Decisions)
	}
}

func TestDecisions_VoltageTransformerIsAnEndOnlyAlone(t *testing.T) {
	b := newBuilder()
	bus := b.busbar(0, 400, 100, 1, 100, 200)
	n := b.chain(bus[0], 100, 100, 1, "162", "41")
	b.line(n, 1)
	b.element("55", 140, 200, 1, n)
	b.chain(bus[1], 200, 100, 1, "162", "55")
	if p := Designate(b.d, testOptions); len(p.Decisions) != 0 {
		t.Errorf("a VT on a line, and a busbar VT connection, are one connection each: %+v", p.Decisions)
	}
}
