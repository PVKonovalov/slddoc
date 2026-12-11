package windingorder

import (
	"bytes"
	"strings"
	"testing"

	"github.com/PVKonovalov/slddoc/internal/model"
	"github.com/PVKonovalov/slddoc/internal/render"
	"github.com/PVKonovalov/slddoc/internal/repair"
)

func f(v float64) *float64 { return &v }
func i(v int) *int         { return &v }

// transformer is a 3-winding transformer with the 10 kV winding first, then 110, then 35.
func transformer() model.Diagram {
	return model.Diagram{
		Width: 400, Height: 400, LastID: 10,
		VoltageClasses: []model.VoltageClass{{ID: 1, Name: "110 kV", Color: "red"}, {ID: 2, Name: "35 kV", Color: "green"}, {ID: 3, Name: "10 kV", Color: "blue"}},
		Nodes:          []model.Node{{ID: 1}, {ID: 2}, {ID: 3}},
		Elements: []model.Element{{
			ID: 5, Class: model.ClassPowerTransformer, Shape: "47", Name: "T1", X: 200, Y: 200,
			Ports: []model.Port{{Name: "1", Node: 1, MRID: "t10"}, {Name: "2", Node: 2, MRID: "t110"}, {Name: "3", Node: 3, MRID: "t35"}},
			Windings: []model.TransformerWinding{
				{Voltage: 3, Scheme: model.SchemeDelta, MRID: "w10", PhaseAngleClock: i(0)},
				{Voltage: 1, Scheme: model.SchemeWyeN, Grounding: model.GroundingSolid, MRID: "w110", TapChanger: true, Terminal: model.TerminalLeft, RatedU: f(115)},
				{Voltage: 2, Scheme: model.SchemeWye, MRID: "w35", PhaseAngleClock: i(5)},
			},
		}},
	}
}

func svg(t *testing.T, d model.Diagram) string {
	t.Helper()
	lib := render.NewSymbolLibrary(map[string]string{})
	var buf bytes.Buffer
	if err := render.Render(&d, lib, &buf, render.Static, "", nil); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestCheck(t *testing.T) {
	d := transformer()
	rep := Check(&d)
	if len(rep.Misordered) != 1 || rep.Misordered[0].Element != 5 || rep.Misordered[0].Windings[0].KV != 10 || rep.Misordered[0].Windings[1].KV != 115 {
		t.Errorf("misordered = %+v", rep.Misordered)
	}
	d.Elements[0].Windings[2].Voltage = 0
	rep = Check(&d)
	if len(rep.Misordered) != 0 || len(rep.Unknown) != 1 {
		t.Errorf("a winding without a voltage must be reported, not guessed: %+v", rep)
	}
	if Reorder(&d, nil) != 0 || d.Elements[0].Windings[0].MRID != "w10" {
		t.Error("a transformer with an unknown voltage must be left alone")
	}
}

func TestReorderKeepsPictureAndTopology(t *testing.T) {
	d := transformer()
	before := svg(t, d)
	terminalsBefore := repair.SymbolTerminals(&d.Elements[0], nil)
	// What each node is joined to, by the point it sits at.
	nodeAt := map[int]model.Point{}
	for n, p := range terminalsBefore {
		nodeAt[d.Elements[0].Ports[n].Node] = p
	}

	if got := Reorder(&d, nil); got != 1 {
		t.Fatalf("reordered %d transformers", got)
	}
	e := d.Elements[0]
	if e.Windings[0].MRID != "w110" || e.Windings[1].MRID != "w35" || e.Windings[2].MRID != "w10" {
		t.Errorf("windings = %+v", e.Windings)
	}
	if rep := Check(&d); len(rep.Misordered) != 0 {
		t.Errorf("still misordered: %+v", rep)
	}
	if after := svg(t, d); after != before {
		t.Errorf("the SVG changed:\n%s\n---\n%s", before, after)
	}
	for n, p := range repair.SymbolTerminals(&d.Elements[0], nil) {
		if want := nodeAt[e.Ports[n].Node]; want != p {
			t.Errorf("port %s (node %d) is at %v, was at %v", e.Ports[n].Name, e.Ports[n].Node, p, want)
		}
	}
	if e.Ports[0].MRID != "t110" || e.Ports[0].Node != 2 || e.Ports[2].Node != 1 {
		t.Errorf("ports = %+v", e.Ports)
	}
	if !e.Windings[0].TapChanger || e.Windings[0].Terminal != model.TerminalLeft || e.Windings[0].Scheme != model.SchemeWyeN {
		t.Errorf("a winding's own data must travel with it: %+v", e.Windings[0])
	}
	// Slots (1-based): the 110 kV winding was drawn in slot 2, the 35 kV one in slot 3, the 10 kV one in slot 1.
	if e.Windings[0].Slot != 2 || e.Windings[1].Slot != 3 || e.Windings[2].Slot != 1 {
		t.Errorf("slots = %d %d %d", e.Windings[0].Slot, e.Windings[1].Slot, e.Windings[2].Slot)
	}
	// Clocks: end 1 is 0; 35 kV was 5 with the 10 kV winding (0) as reference, now (5 - 0) mod 12 from 110 kV (nil = 0).
	if *e.Windings[0].PhaseAngleClock != 0 || *e.Windings[1].PhaseAngleClock != 5 || *e.Windings[2].PhaseAngleClock != 0 {
		t.Errorf("clocks = %d %d %d", *e.Windings[0].PhaseAngleClock, *e.Windings[1].PhaseAngleClock, *e.Windings[2].PhaseAngleClock)
	}
	if Reorder(&d, nil) != 0 {
		t.Error("reordering twice must change nothing")
	}
}

func TestReorderTwoWindingClock(t *testing.T) {
	d := model.Diagram{
		VoltageClasses: []model.VoltageClass{{ID: 1, Name: "110 kV"}, {ID: 2, Name: "10 kV"}},
		Elements: []model.Element{{ID: 1, Class: model.ClassPowerTransformer, Shape: "47",
			Ports:    []model.Port{{Name: "1", Node: 1}, {Name: "2", Node: 2}},
			Windings: []model.TransformerWinding{{Voltage: 2, PhaseAngleClock: i(0)}, {Voltage: 1, PhaseAngleClock: i(1)}}}},
	}
	Reorder(&d, []int{1})
	w := d.Elements[0].Windings
	if w[0].Voltage != 1 || *w[0].PhaseAngleClock != 0 || *w[1].PhaseAngleClock != 11 {
		t.Errorf("windings = %+v %+v", w[0], w[1])
	}
	if !strings.Contains(svg(t, d), "<circle") {
		t.Error("renders")
	}
}

func TestReorderOnlyChosen(t *testing.T) {
	d := transformer()
	if Reorder(&d, []int{99}) != 0 || d.Elements[0].Windings[0].MRID != "w10" {
		t.Error("an id that is not a misordered transformer must change nothing")
	}
}
