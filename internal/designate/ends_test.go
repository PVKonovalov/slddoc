package designate

import (
	"maps"
	"slices"
	"testing"

	"github.com/PVKonovalov/slddoc/internal/model"
)

func init() { classOf["170"] = model.ClassCapacitorBank }

var endOptions = func() Options {
	o := testOptions
	o.LetterCodes = maps.Clone(testOptions.LetterCodes)
	o.LetterCodes["170"], o.LetterCodes["330001"] = "RA", "LA"
	return o
}()

// pool returns the elements BuildHierarchy leaves in no connection, sorted.
func pool(h Hierarchy) []int {
	var out []int
	for _, a := range h.Pool {
		out = append(out, a.Element)
	}
	out = append(out, h.Unplaced...)
	slices.Sort(out)
	return out
}

func assigned(h Hierarchy, id int) int {
	for _, a := range h.Assign {
		if a.Element == id {
			return a.Function
		}
	}
	return 0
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

func TestOwnerOfEnds_Diameter(t *testing.T) {
	b, qa1, qa2, qa3 := diameter()
	h := BuildHierarchy(b.d, endOptions)
	f1, f3 := assigned(h, qa1), assigned(h, qa3)
	if f1 == 0 || f3 == 0 || f1 == f3 {
		t.Errorf("each outer breaker belongs to its own line: %d %d", f1, f3)
	}
	if !slices.Equal(pool(h), []int{qa2}) {
		t.Errorf("only the middle breaker is shared: pool %v, middle %d", pool(h), qa2)
	}
}

func TestOwnerOfEnds_PlainFeedersHaveNoPool(t *testing.T) {
	b, _ := substation()
	if h := BuildHierarchy(b.d, endOptions); len(pool(h)) != 0 {
		t.Errorf("single-end connections leave nothing: %v", pool(h))
	}
}

// filter group: a feeder breaker, a run, and several banks each with its own breaker.
func TestOwnerOfEnds_FilterGroup(t *testing.T) {
	for _, wired := range []bool{false, true} {
		b := newBuilder()
		bus := b.busbar(0, 600, 100, 1, 100)
		run := b.chain(bus[0], 100, 100, 1, "162", "41")
		type bank struct{ breaker, bank int }
		var banks []bank
		runs := []int{run}
		for i := 0; i < 3; i++ {
			at := run
			if wired && i > 0 {
				at = b.node(100+float64(i)*100, 190)
				b.wire(model.KindBusWork, runs[len(runs)-1], at)
				runs = append(runs, at)
			}
			x := 100 + float64(i)*100
			p := b.node(x, 300)
			br := b.element("41", x, 240, 1, at, p)
			bk := b.element("170", x, 330, 1, p)
			banks = append(banks, bank{br, bk})
		}
		h := BuildHierarchy(b.d, endOptions)
		seen := map[int]bool{}
		for _, k := range banks {
			fb, fk := assigned(h, k.breaker), assigned(h, k.bank)
			if fb == 0 || fb != fk || seen[fb] {
				t.Errorf("wired=%v: a bank and its breaker form one connection of their own: %d %d", wired, fb, fk)
			}
			seen[fb] = true
		}
		if got := pool(h); len(got) != 2 {
			t.Errorf("wired=%v: only the shared run (the feeder breaker and disconnector) is left: %v", wired, got)
		}
	}
}

func TestOwnerOfEnds_LineAndTransformer(t *testing.T) {
	b := newBuilder()
	bus := b.busbar(0, 400, 100, 1, 100)
	n := b.chain(bus[0], 100, 100, 1, "162", "41")
	b.line(n, 1)
	tr := b.element("47", 100, 220, 0, n, b.node(100, 300))
	h := BuildHierarchy(b.d, endOptions)
	if len(pool(h)) != 2 || assigned(h, tr) == 0 {
		t.Errorf("the shared disconnector and breaker are the pool, the transformer has a connection: %v", pool(h))
	}
}

func TestOwnerOfEnds_LoadAndLine(t *testing.T) {
	b := newBuilder()
	bus := b.busbar(0, 400, 100, 1, 100)
	n := b.chain(bus[0], 100, 100, 1, "162", "41")
	b.line(n, 1)
	load := b.element("330001", 100, 260, 1, n)
	h := BuildHierarchy(b.d, endOptions)
	if len(pool(h)) != 2 || assigned(h, load) == 0 {
		t.Errorf("a load and a line on one part: shared run in the pool, the load in a connection: %v", pool(h))
	}
}

func TestOwnerOfEnds_EndClassesAreConfigurable(t *testing.T) {
	b := newBuilder()
	bus := b.busbar(0, 400, 100, 1, 100)
	n := b.chain(bus[0], 100, 100, 1, "162", "41")
	b.line(n, 1)
	b.element("330001", 100, 260, 1, n)
	opt := endOptions
	opt.EndClasses = []model.Class{model.ClassPowerTransformer}
	if h := BuildHierarchy(b.d, opt); len(pool(h)) != 0 {
		t.Errorf("a load is no end when the setting leaves it out: %v", pool(h))
	}
}

func TestOwnerOfEnds_PinnedNeighbourDecidesItselfOnly(t *testing.T) {
	b, qa1, qa2, qa3 := diameter()
	b.d.Functions = []model.Function{{ID: 500, Kind: model.FunctionVoltageLevel, Code: "E", Number: 1}, {ID: 501, Parent: 500, Kind: model.FunctionOutgoingFeeder, Code: "H", Number: 1, Digits: 2}}
	for i := range b.d.Elements {
		if e := &b.d.Elements[i]; e.ID == qa1 {
			e.Function, e.Pinned = 501, true
		}
	}
	h := BuildHierarchy(b.d, endOptions)
	if assigned(h, qa1) != 0 || assigned(h, qa3) == 0 || !slices.Equal(pool(h), []int{qa2}) {
		t.Errorf("a pinned element is never moved and decides only itself: pool %v", pool(h))
	}
}

func TestBuildHierarchy_PinnedWithoutFunctionStaysInThePool(t *testing.T) {
	b, _ := substation()
	var breaker int
	for i := range b.d.Elements {
		if e := &b.d.Elements[i]; e.Class == model.ClassBreaker {
			e.Pinned, breaker = true, e.ID
			break
		}
	}
	h := BuildHierarchy(b.d, endOptions)
	if assigned(h, breaker) != 0 || !slices.Contains(pool(h), breaker) {
		t.Errorf("the user decided: in no connection; pool %v", pool(h))
	}
	b.d.Elements[0].Pinned = false
	for i := range b.d.Elements {
		if b.d.Elements[i].ID == breaker {
			b.d.Elements[i].Pinned = false
		}
	}
	if h := BuildHierarchy(b.d, endOptions); assigned(h, breaker) == 0 {
		t.Error("released, a later build assigns it again")
	}
	plan := Designate(b.d, endOptions)
	for i := range b.d.Elements {
		if b.d.Elements[i].ID == breaker {
			b.d.Elements[i].Pinned = true
		}
	}
	plan = Designate(b.d, endOptions)
	for _, r := range plan.Rows {
		if r.Element == breaker {
			t.Errorf("Designate leaves a pinned element without a function alone: %+v", r)
		}
	}
}

func TestOwnerOfEnds_NotForPartsReachingNoBusbar(t *testing.T) {
	b, _ := substation()
	n := b.chain(b.node(900, 100), 900, 100, 1, "162", "41")
	b.line(n, 1)
	b.element("330001", 900, 260, 1, n)
	BuildHierarchy(b.d, endOptions)
}

func TestOwnerOfEnds_VoltageTransformerIsAnEndOnlyAlone(t *testing.T) {
	b := newBuilder()
	bus := b.busbar(0, 400, 100, 1, 100, 200)
	n := b.chain(bus[0], 100, 100, 1, "162", "41")
	b.line(n, 1)
	b.element("55", 140, 200, 1, n)
	b.chain(bus[1], 200, 100, 1, "162", "55")
	if h := BuildHierarchy(b.d, endOptions); len(pool(h)) != 0 {
		t.Errorf("a VT on a line, and a busbar VT connection, are one connection each: %v", pool(h))
	}
}

func TestBuildHierarchy_DrawingHelpersMakeNoConnection(t *testing.T) {
	classOf["7"] = model.ClassJunctionPoint
	opt := endOptions
	opt.LetterCodes = maps.Clone(endOptions.LetterCodes)
	opt.LetterCodes["7"] = "XJ"
	b := newBuilder()
	bus := b.busbar(0, 400, 100, 1, 100, 200)
	b.element("7", 100, 100, 1, bus[0])
	b.line(b.chain(bus[1], 200, 100, 1, "162", "41"), 1)
	h := BuildHierarchy(b.d, opt)
	for _, f := range h.Functions {
		if f.Kind == model.FunctionOther {
			t.Errorf("a junction point alone is no connection: %+v", f)
		}
	}
}
