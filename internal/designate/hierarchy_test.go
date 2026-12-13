package designate

import (
	"testing"

	"github.com/PVKonovalov/slddoc/internal/model"
)

func fnByName(h Hierarchy, name string) *model.Function {
	for i := range h.Functions {
		if h.Functions[i].Name == name {
			return &h.Functions[i]
		}
	}
	return nil
}

func TestBuildHierarchy_NoNames(t *testing.T) {
	b, _ := substation()
	for i := range b.d.Elements {
		if b.d.Elements[i].Class == model.ClassPowerTransformer {
			b.d.Elements[i].Name = "TR-1"
		}
	}
	for i := range b.d.Connectors {
		if b.d.Connectors[i].Kind == model.KindOverheadLine {
			b.d.Connectors[i].Name = "Line " + string(rune('A'+i))
		}
	}
	before := names(b.d)
	h := BuildHierarchy(b.d, testOptions)
	if len(h.Assign) == 0 || len(h.Functions) == 0 {
		t.Fatalf("nothing built: %+v", h)
	}
	if got := names(b.d); len(got) != len(before) || len(b.d.Functions) != 0 {
		t.Error("the diagram is not changed")
	}
	levels := 0
	for _, f := range h.Functions {
		if f.Kind == model.FunctionVoltageLevel {
			levels++
			if f.Name != "110 kV" && f.Name != "10 kV" {
				t.Errorf("a level is named after its voltage class: %+v", f)
			}
		}
	}
	if levels != 2 {
		t.Errorf("levels = %d", levels)
	}
	if f := fnByName(h, "TR-1"); f == nil || f.Kind != model.FunctionTransformer {
		t.Errorf("a transformer connection takes its transformer's name: %+v", h.Functions)
	}
	if fnByName(h, "Line A") == nil && fnByName(h, "Line B") == nil {
		t.Errorf("a line connection takes its line's name: %+v", h.Functions)
	}
}

func TestBuildHierarchy_ElementsWithoutLetterCodes(t *testing.T) {
	b, _ := substation()
	opt := testOptions
	opt.LetterCodes = nil
	h := BuildHierarchy(b.d, opt)
	if len(h.Assign) == 0 {
		t.Error("the hierarchy does not depend on letter codes")
	}
}

func TestBuildHierarchy_NeverMovesAssigned(t *testing.T) {
	b, _ := substation()
	apply(b.d, Designate(b.d, testOptions))
	var moved *model.Element
	var other int
	for i := range b.d.Elements {
		e := &b.d.Elements[i]
		if e.Class != model.ClassBreaker || e.Function == 0 {
			continue
		}
		if moved == nil {
			moved = e
		} else if e.Function != moved.Function {
			other = e.Function
		}
	}
	moved.Function = other
	h := BuildHierarchy(b.d, testOptions)
	for _, a := range h.Assign {
		if a.Element == moved.ID {
			t.Errorf("an assigned element is never moved: %+v", a)
		}
	}
	found := false
	for _, d := range h.Differences {
		found = found || d.Element == moved.ID && d.Saved == other
	}
	if !found {
		t.Errorf("the difference is reported: %+v", h.Differences)
	}
	moved.Pinned = true
	for _, d := range BuildHierarchy(b.d, testOptions).Differences {
		if d.Element == moved.ID {
			t.Errorf("a pinned element is a decision, not a difference: %+v", d)
		}
	}
}

func TestBuildHierarchy_LevelsSharingAClassGetUniqueNames(t *testing.T) {
	b := newBuilder()
	for _, x := range []float64{100, 600} {
		bus := b.busbar(x-50, x+50, 100, 1, x)
		b.d.Elements[len(b.d.Elements)-1].Name = map[float64]string{100: "BUS1", 600: "BUS2"}[x]
		b.line(b.chain(bus[0], x, 100, 1, "162", "41"), 1)
	}
	h := BuildHierarchy(b.d, testOptions)
	if fnByName(h, "110 kV BUS1") == nil || fnByName(h, "110 kV BUS2") == nil {
		t.Errorf("levels sharing a class append their busbar's name: %+v", h.Functions)
	}
}

func TestBuildHierarchy_KeepsGivenNames(t *testing.T) {
	b, _ := substation()
	apply(b.d, Designate(b.d, testOptions))
	b.d.Functions[0].Name = "Mine"
	h := BuildHierarchy(b.d, testOptions)
	if h.Functions[0].Name != "Mine" {
		t.Errorf("an existing name is never replaced: %+v", h.Functions[0])
	}
}

func TestBuildHierarchy_NamesSavedFunctions(t *testing.T) {
	d := &model.Diagram{
		VoltageClasses: []model.VoltageClass{{ID: 1, Name: "400 kV"}},
		Functions: []model.Function{
			{ID: 10, Kind: model.FunctionVoltageLevel, Voltage: 1},
			{ID: 11, Kind: model.FunctionVoltageLevel, Voltage: 1},
			{ID: 12, Kind: model.FunctionVoltageLevel, Voltage: 1},
			{ID: 13, Kind: model.FunctionVoltageLevel, Voltage: 1, Name: "Hand"},
			{ID: 14, Kind: model.FunctionVoltageLevel, Voltage: 1},
			{ID: 20, Parent: 10, Kind: model.FunctionOther},
			{ID: 21, Parent: 11, Kind: model.FunctionOther, Name: "Set"},
			{ID: 22, Parent: 12, Kind: model.FunctionOther},
		},
		Elements: []model.Element{
			{ID: 1, Class: model.ClassLoad, Name: "Load A", Function: 20},
			{ID: 2, Class: model.ClassLoad, Name: "Load B", Function: 21},
			{ID: 3, Class: model.ClassBreaker, Name: "QF1", Function: 22},
		},
	}
	h := BuildHierarchy(d, testOptions)
	got := map[int]string{}
	for _, f := range h.Functions {
		got[f.ID] = f.Name
	}
	want := map[int]string{10: "400 kV", 11: "400 kV #2", 12: "400 kV #3", 13: "Hand", 14: "", 20: "Load A", 21: "Set", 22: ""}
	for id, name := range want {
		if got[id] != name {
			t.Errorf("function %d: got %q, want %q", id, got[id], name)
		}
	}
}
