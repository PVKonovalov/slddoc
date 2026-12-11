package pscx

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/PVKonovalov/slddoc/internal/model"
)

var testOptions = Options{
	Grid:      10,
	Terminals: map[string][]model.Point{"173": {{}}, "330001": {{}}, "330002": {{}}, "388": {{Y: -10}, {Y: 10}}},
	Classes: map[string]model.Class{"24": model.ClassBusBarSection, "47": model.ClassPowerTransformer, "173": model.ClassGenerator,
		"330001": model.ClassLoad, "388": model.ClassCapacitor},
	Mapping: map[string]Mapping{
		"master:xfmr-3p2w": {AsTransformer, "47"}, "master:source3": {AsSource, "173"}, "master:source_3": {AsSource, "173"},
		"master:fixed_load": {AsLoad, "330001"}, "master:capacitor": {AsCapacitor, "388"},
	},
}

func parseSample(t *testing.T, bus string) *Case {
	t.Helper()
	return parseFile(t, "testdata/ieee_"+bus+"_bus.pscx")
}

func parseFile(t *testing.T, path string) *Case {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	c, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// build imports a sample and returns it as saved and loaded again.
func build(t *testing.T, bus string) (*Result, *model.Diagram) {
	t.Helper()
	res, err := Build(parseSample(t, bus), testPorts, testOptions)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := res.Diagram.Save(&buf); err != nil {
		t.Fatal(err)
	}
	d, err := model.Load(&buf)
	if err != nil {
		t.Fatal(err)
	}
	return res, d
}

func sourceSets(d *model.Diagram) []model.ParamSet {
	var out []model.ParamSet
	add := func(sp *model.SourceParams) {
		if sp != nil {
			out = append(out, sp.Sets...)
		}
	}
	add(d.SourceParams)
	for _, e := range d.Elements {
		add(e.SourceParams)
	}
	for _, c := range d.Connectors {
		add(c.SourceParams)
	}
	for _, l := range d.Labels {
		add(l.SourceParams)
	}
	return out
}

// Every parameter of every component of the case is in the saved diagram, as written.
func TestNothingLost(t *testing.T) {
	for _, tc := range cases {
		_, d := build(t, tc.bus)
		have := map[model.SourceParam]int{}
		for _, set := range sourceSets(d) {
			for _, p := range set.Params {
				have[p]++
			}
		}
		c := parseSample(t, tc.bus)
		want := map[model.SourceParam]int{}
		need := func(params Params) {
			for _, p := range params {
				value, unit := model.SplitUnit(p.Value)
				want[model.SourceParam{Name: p.Name, Value: value, Unit: unit}]++
			}
		}
		need(c.Settings)
		for _, def := range c.Definitions {
			if def.Canvas == nil || def.Name == "Station" {
				continue
			}
			for _, u := range def.Canvas.Users {
				need(u.Params)
			}
			for _, w := range def.Canvas.Wires {
				need(w.Params)
				if w.User != nil {
					need(w.User.Params)
				}
			}
			for _, s := range def.Canvas.Stickies {
				need(s.Params)
			}
		}
		for p, n := range want {
			if have[p] < n {
				t.Errorf("%s: %s=%q [%s] kept %d of %d times", tc.bus, p.Name, p.Value, p.Unit, have[p], n)
				break
			}
		}
	}
}

// The diagram's connections are the ones traced from the drawing: terminals share a node group exactly when their
// PSCAD ports share a net.
func TestBuiltConnections(t *testing.T) {
	for _, tc := range cases {
		res, d := build(t, tc.bus)
		var uf unionFind
		ids := map[int]int{}
		id := func(n int) int {
			if _, ok := ids[n]; !ok {
				ids[n] = uf.add()
			}
			return ids[n]
		}
		busGroup := map[string]int{}
		for _, e := range d.Elements {
			if e.Class != model.ClassBusBarSection {
				continue
			}
			for _, p := range e.Ports {
				uf.join(id(p.Node), id(e.Ports[0].Node))
			}
			busGroup[e.Name] = id(e.Ports[0].Node)
		}
		byID := map[int]model.Element{}
		for _, e := range d.Elements {
			byID[e.ID] = e
		}
		for _, c := range d.Connectors {
			if c.Kind != model.KindOverheadLine {
				uf.join(id(c.From), id(c.To))
			}
			if len(c.Points) < 2 {
				t.Errorf("%s: connector %d %s has no path", tc.bus, c.ID, c.Name)
				continue
			}
			for i := 1; i < len(c.Points); i++ {
				if c.Points[i-1].X != c.Points[i].X && c.Points[i-1].Y != c.Points[i].Y {
					t.Errorf("%s: connector %d %s is not orthogonal: %v", tc.bus, c.ID, c.Name, c.Points)
					break
				}
			}
		}
		// Each bus's group, and no two buses in one.
		seen := map[int]string{}
		for name, g := range busGroup {
			if other, ok := seen[uf.find(g)]; ok {
				t.Errorf("%s: buses %s and %s are joined", tc.bus, name, other)
			}
			seen[uf.find(g)] = name
		}
		busOf := func(node int) string { return seen[uf.find(id(node))] }
		lines := 0
		for _, c := range d.Connectors {
			if c.Kind != model.KindOverheadLine {
				continue
			}
			lines++
			i := slices.IndexFunc(res.Topology.Lines, func(l *Line) bool { return l.Name == c.Name })
			l := res.Topology.Lines[i]
			got := []string{busOf(c.From), busOf(c.To)}
			want := []string{res.Topology.BusNames(l.Ends[0].Net)[0], res.Topology.BusNames(l.Ends[1].Net)[0]}
			if !slices.Equal(got, want) {
				t.Errorf("%s: line %s joins %v, want %v", tc.bus, c.Name, got, want)
			}
		}
		if lines != tc.lines {
			t.Errorf("%s: %d lines", tc.bus, lines)
		}
		for comp, i := range map[string]int{"master:fixed_load": tc.loads} {
			got := 0
			for _, e := range d.Elements {
				if e.Class == model.ClassLoad && busOf(e.Ports[0].Node) != "" {
					got++
				}
			}
			if got != i {
				t.Errorf("%s: %d %s on a bus, want %d", tc.bus, got, comp, i)
			}
		}
		for _, e := range d.Elements {
			if e.Class == model.ClassPowerTransformer && (busOf(e.Ports[0].Node) == "" || busOf(e.Ports[1].Node) == "") ||
				e.Class == model.ClassGenerator && busOf(e.Ports[0].Node) == "" {
				t.Errorf("%s: %s %d %s is not on a bus", tc.bus, e.Class, e.ID, e.Name)
			}
		}
	}
}

func near(a, b float64) bool { return math.Abs(a-b) <= 1e-9*max(math.Abs(a), math.Abs(b), 1e-12) }

// within says v prints as the note's text does: no further than half its last digit.
func within(v float64, text string) bool {
	note, _ := strconv.ParseFloat(text, 64)
	mantissa, exponent, digits := text, 0, 0
	for i, r := range text {
		if r == 'E' || r == 'e' {
			mantissa = text[:i]
			exponent, _ = strconv.Atoi(text[i+1:])
		}
	}
	for i, r := range mantissa {
		if r == '.' {
			digits = len(mantissa) - i - 1
		}
	}
	return math.Abs(v-note) <= 0.5000001*math.Pow10(exponent-digits)
}

func TestElectricalAgainstNotes(t *testing.T) {
	var notes map[string]struct{ Sources, Lines, Loads [][]string }
	data, err := os.ReadFile("testdata/notes.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &notes); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		_, d := build(t, tc.bus)
		nodeBus := map[int]int{}
		kv := map[int]float64{}
		for i := range d.Elements {
			e := &d.Elements[i]
			if e.Class == model.ClassBusBarSection {
				n, _ := strconv.Atoi(trailing.FindString(e.Name))
				for _, vc := range d.VoltageClasses {
					if vc.ID == e.Voltage {
						v, _ := ParseQuantity(vc.Name[:len(vc.Name)-3])
						kv[n] = v.Value
					}
				}
				for _, p := range e.Ports {
					nodeBus[p.Node] = n
				}
			}
		}
		for _, c := range d.Connectors {
			if c.Kind == model.KindBusWork {
				if n := nodeBus[c.To]; n != 0 {
					nodeBus[c.From] = n
				}
			}
		}
		note := notes[tc.bus]

		found := map[int]bool{}
		for _, c := range d.Connectors {
			if c.Kind != model.KindOverheadLine {
				continue
			}
			a, b := nodeBus[c.From], nodeBus[c.To]
			for i, row := range note.Lines {
				from, _ := strconv.Atoi(row[0])
				to, _ := strconv.Atoi(row[1])
				if found[i] || min(a, b) != min(from, to) || max(a, b) != max(from, to) {
					continue
				}
				el := c.Electrical
				if el == nil || el.R == nil || el.X == nil || el.Bch == nil || el.Length == nil {
					t.Errorf("%s: line %s has no impedance", tc.bus, c.Name)
					break
				}
				zb, meters := kv[from]*kv[from]/100, *el.Length*1000
				r, x, bb := *el.R/zb, *el.X/zb, *el.Bch*zb
				// The notes give pu per metre: the 9, 39 and 118 cases have 1 m lines, the 30 case 100 km ones.
				// Parallel lines share a bus pair: take the row this line matches.
				if within(r/meters, row[2]) && within(x/meters, row[3]) && within(bb/meters, row[4]) {
					found[i] = true
					break
				}
			}
		}
		for i, row := range note.Lines {
			// The 39 note prints line 28-29's B ten times small: the case and the IEEE data say 0.249.
			if typo := tc.bus == "39" && row[0] == "28" && row[1] == "29"; found[i] == typo {
				t.Errorf("%s: note line %v matched = %v", tc.bus, row, found[i])
			}
		}

		loadAt := map[int]*model.Electrical{}
		sourceAt := map[int]*model.Electrical{}
		for _, e := range d.Elements {
			switch e.Class {
			case model.ClassLoad:
				loadAt[nodeBus[e.Ports[0].Node]] = e.Electrical
			case model.ClassGenerator:
				sourceAt[nodeBus[e.Ports[0].Node]] = e.Electrical
			}
		}
		for _, row := range note.Loads {
			bus, _ := strconv.Atoi(row[0])
			el := loadAt[bus]
			p, _ := strconv.ParseFloat(row[1], 64)
			q, _ := strconv.ParseFloat(row[2], 64)
			// PO is written to 5-7 digits, so the note's value is met to that precision.
			if el == nil || math.Abs(*el.P/100-p) > 1e-4 || math.Abs(*el.Q/100-q) > 1e-4 {
				t.Errorf("%s: load at bus %d differs from the note %v: %v", tc.bus, bus, row, show(el))
			}
		}
		for _, row := range note.Sources {
			bus, _ := strconv.Atoi(row[0])
			el := sourceAt[bus]
			if el == nil || el.USet == nil || el.UAngle == nil || el.P == nil || el.Q == nil {
				t.Errorf("%s: source at bus %d has no values", tc.bus, bus)
				continue
			}
			u := *el.USet
			if tc.bus != "118" {
				u *= *el.RatedU // the note gives kV
			}
			got := []float64{u, *el.UAngle, -*el.P / 100, -*el.Q / 100}
			for i, g := range got {
				v, _ := strconv.ParseFloat(row[i+1], 64)
				// The notes round: angles to two decimals, the rest to the digits they print.
				tolerance := 6e-4 * max(1, math.Abs(v))
				if i == 1 {
					tolerance = 0.0051
				}
				if !within(g, row[i+1]) && math.Abs(g-v) > tolerance {
					t.Errorf("%s: source at bus %d column %d = %v, note %v", tc.bus, bus, i+1, g, row[i+1])
				}
			}
		}
	}
}

func show(e *model.Electrical) string {
	data, _ := json.Marshal(e)
	return string(data)
}

// The hand-computed check values of docs/PSCX_FORMAT.md §6, and one derived zero sequence.
func TestCheckValues(t *testing.T) {
	_, d := build(t, "39")
	line := func(d *model.Diagram, name string) *model.Electrical {
		for _, c := range d.Connectors {
			if c.Name == name {
				return c.Electrical
			}
		}
		t.Fatalf("no line %s", name)
		return nil
	}
	el := line(d, "T6_11")
	zb, omega := 230.0*230.0/100, 2*math.Pi*60
	r1, x1, b1 := 0.0007*zb, 0.0082*zb, 0.1389/zb
	for name, v := range map[string][2]float64{
		"r": {*el.R, r1}, "x": {*el.X, x1}, "bch": {*el.Bch, b1}, "length": {*el.Length, 0.001},
	} {
		if !near(v[0], v[1]) {
			t.Errorf("6-11 %s = %v, want %v", name, v[0], v[1])
		}
	}
	if math.Abs(*el.R-0.3703) > 1e-4 || math.Abs(*el.X-4.3378) > 1e-4 || math.Abs(*el.Bch/omega-6.965e-7) > 1e-10 {
		t.Errorf("6-11 = %s", show(el))
	}
	// Estim=1: r0 = REst r1, x0 = ZEst TEst x1, b0 = b1 TEst / ZEst, with the row's own ratios.
	if !near(*el.R0, 10.15*r1) || !near(*el.X0, 1.915*1.36*x1) || !near(*el.B0ch, b1*1.36/1.915) {
		t.Errorf("6-11 r0 = %v", *el.R0)
	}
	if *d.Frequency != 60 {
		t.Errorf("frequency = %v", *d.Frequency)
	}
	for _, e := range d.Elements {
		if e.Class == model.ClassCapacitor && math.Abs(*e.Electrical.BPerSection-1.8902e-3) < 1e-7 {
			return
		}
	}
	t.Error("no capacitor with b = 1.8902e-3 S")
}

func TestCoupledPIAndTaps(t *testing.T) {
	_, d := build(t, "30")
	zb := 33.0 * 33.0 / 100
	for _, c := range d.Connectors {
		if c.Name != "T21_22" {
			continue
		}
		el := c.Electrical
		if !within(*el.R/zb, "0.0116") || !within(*el.X/zb, "0.0236") || !within(*el.Bch*zb, "0.0001") {
			t.Errorf("coupled PI = %s", show(el))
		}
	}
	res, d := build(t, "39")
	var ratios []float64
	unconnected := 0
	for _, e := range d.Elements {
		if e.Class != model.ClassPowerTransformer {
			continue
		}
		if r := e.Windings[0].TapRatio; r != nil {
			ratios = append(ratios, *r)
		}
		for _, s := range e.SourceParams.Sets {
			if s.Role == "attached-unconnected" {
				unconnected++
			}
		}
	}
	if len(ratios) != 9 || unconnected != 3 {
		t.Errorf("tap ratios %v, unconnected %d; log %v", ratios, unconnected, res.Report.Log)
	}
}

// A 345/138 case whose transformers hold off-nominal ratios in their winding voltages: the buses keep the system's.
func TestNodeVoltages(t *testing.T) {
	_, d := build(t, "118")
	var names []string
	for _, vc := range d.VoltageClasses {
		names = append(names, vc.Name)
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"138 kV", "345 kV"}) {
		t.Errorf("voltage classes = %v", names)
	}
}

// An off-nominal winding keeps its own rated voltage: the difference from its node's is the transformer's ratio. The
// windings are in CIM's end order, so the 345 kV one is end 1 although PSCAD's winding 1 is the 138 kV side, with the
// drawing and the wires unchanged (the windings keep their slots) and the report's field paths following the swap.
func TestOffNominalWinding(t *testing.T) {
	res, d := build(t, "118")
	i := slices.IndexFunc(d.Elements, func(e model.Element) bool { return e.Name == "TF_5_8_1" })
	if i < 0 {
		t.Fatal("no transformer TF_5_8_1")
	}
	w := d.Elements[i].Windings
	class := map[int]string{}
	for _, vc := range d.VoltageClasses {
		class[vc.ID] = vc.Name
	}
	if *w[0].RatedU != 345 || class[w[0].Voltage] != "345 kV" || *w[1].RatedU != 142.14 || class[w[1].Voltage] != "138 kV" {
		t.Errorf("windings: %v kV on %s, %v kV on %s", *w[0].RatedU, class[w[0].Voltage], *w[1].RatedU, class[w[1].Voltage])
	}
	if w[0].Slot != 2 || w[1].Slot != 1 {
		t.Errorf("slots = %d %d, want 2 1: the 345 kV winding is still drawn where PSCAD's winding 2 was", w[0].Slot, w[1].Slot)
	}
	for _, it := range res.Report.Items {
		if it.Name != "TF_5_8_1" {
			continue
		}
		for _, m := range it.Mapped {
			if m.Param == "V1" && m.Field != "windings[1].ratedU" || m.Param == "V2" && m.Field != "windings[0].ratedU" {
				t.Errorf("%s went into %s", m.Param, m.Field)
			}
		}
	}
	for _, e := range d.Elements {
		if e.Class != model.ClassPowerTransformer || len(e.Windings) < 2 || e.Windings[0].RatedU == nil || e.Windings[1].RatedU == nil {
			continue
		}
		if *e.Windings[0].RatedU < *e.Windings[1].RatedU {
			t.Errorf("%s: end 1 is %v kV and end 2 %v kV", e.Name, *e.Windings[0].RatedU, *e.Windings[1].RatedU)
		}
	}
}
