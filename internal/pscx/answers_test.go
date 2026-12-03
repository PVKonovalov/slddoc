package pscx

import (
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/PVKonovalov/slddoc/internal/model"
)

func synthetic(t *testing.T, answers Answers) (*Result, Options) {
	t.Helper()
	f, err := os.Open("testdata/synthetic.pscx")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	c, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	opt := testOptions
	opt.Answers = answers
	res, err := Build(c, testPorts, opt)
	if err != nil {
		t.Fatal(err)
	}
	return res, opt
}

func element(d *model.Diagram, class model.Class) *model.Element {
	i := slices.IndexFunc(d.Elements, func(e model.Element) bool { return e.Class == class })
	if i < 0 {
		return nil
	}
	return &d.Elements[i]
}

// joined says a chain of buswork leads from node to a port of the named bus.
func joined(d *model.Diagram, node int, bus string) bool {
	seen := map[int]bool{node: true}
	for range d.Connectors {
		for _, c := range d.Connectors {
			if c.Kind == model.KindBusWork && (seen[c.From] || seen[c.To]) {
				seen[c.From], seen[c.To] = true, true
			}
		}
	}
	for _, e := range d.Elements {
		if e.Class == model.ClassBusBarSection && e.Name == bus {
			return slices.ContainsFunc(e.Ports, func(p model.Port) bool { return seen[p.Node] })
		}
	}
	return false
}

// A module with equipment is drawn flattened, in a block to the right, wired to where its port was.
func TestFlattenedModule(t *testing.T) {
	res, _ := synthetic(t, Answers{})
	load := element(res.Diagram, model.ClassLoad)
	if load == nil || !joined(res.Diagram, load.Ports[0].Node, "Bus1") {
		t.Fatalf("the module's load is not on Bus1: %+v", load)
	}
	for _, e := range res.Diagram.Elements {
		if e.Class == model.ClassBusBarSection && e.Points[1].X >= load.X {
			t.Errorf("the load at %v is not right of bus %s", load.X, e.Name)
		}
	}
	if !logged(res.Report, "xnode connects") {
		t.Errorf("the assumption is not logged: %v", res.Report.Log)
	}
	if len(res.Topology.Flattened) != 1 || res.Topology.Unknown["master:xnode"] != 0 {
		t.Errorf("flattened %d, unknown %v", len(res.Topology.Flattened), res.Topology.Unknown)
	}
}

func TestAnalyseAndAnswers(t *testing.T) {
	plain, opt := synthetic(t, Answers{})
	c := parseFile(t, "testdata/synthetic.pscx")
	a, err := Analyse(c, testPorts, opt)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Unknown) != 1 || a.Unknown[0].Defn != "master:breaker1" || len(a.Sources) != 1 || len(a.Modules) != 1 ||
		len(a.Conflicts) != 1 || !a.Conflicts[0].CanFollow || a.Notes != 1 {
		t.Fatalf("analysis = %+v", a)
	}
	var unclassed string
	for _, b := range a.Buses {
		if b.Voltage == 0 {
			unclassed = b.Key
		}
	}
	if unclassed == "" {
		t.Fatalf("no bus of unknown voltage: %+v", a.Buses)
	}

	res, _ := synthetic(t, Answers{
		Unknown: map[string]string{"master:breaker1": "388"}, SourceShape: "330002",
		Voltages: map[string]float64{unclassed: 10}, FollowName: []string{a.Conflicts[0].Key}, Scale: 2, NoNotes: true,
	})
	d := res.Diagram
	if element(d, model.ClassCapacitor) == nil || element(plain.Diagram, model.ClassCapacitor) != nil {
		t.Error("the unknown component is not placed only when asked")
	}
	if !slices.ContainsFunc(d.Elements, func(e model.Element) bool { return e.Shape == "330002" }) {
		t.Error("the source did not take the answered symbol")
	}
	for _, e := range d.Elements {
		if e.Name == "Bus1" && e.Voltage == 0 {
			t.Error("Bus1 has no voltage")
		}
	}
	if d.Width <= plain.Diagram.Width || d.Width != a.Sizes[1].Width {
		t.Errorf("width %v, plain %v, analysed %v", d.Width, plain.Diagram.Width, a.Sizes[1].Width)
	}
	if len(d.Labels) >= len(plain.Diagram.Labels)+1 || slices.ContainsFunc(d.Labels, func(l model.Label) bool { return l.Text == "a note" }) {
		t.Error("the note is drawn")
	}
	for _, conn := range d.Connectors {
		if conn.Name != "T1_3" {
			continue
		}
		var decision []model.SourceParam
		for _, s := range conn.SourceParams.Sets {
			if s.Role == "import-decision" {
				decision = s.Params
			}
		}
		want := []model.SourceParam{{Name: "end", Value: "B"}, {Name: "fromBus", Value: "Bus2"}, {Name: "toBus", Value: "Bus3"}}
		if !reflect.DeepEqual(decision, want) {
			t.Errorf("decision = %v", decision)
		}
		for _, e := range d.Elements {
			if e.Name == "Bus3" && !slices.ContainsFunc(e.Ports, func(p model.Port) bool { return p.Node == conn.To }) {
				t.Error("the line does not end on Bus3")
			}
		}
	}
	if !slices.ContainsFunc(res.Report.Log, func(e LogEntry) bool { return e.Text == "line T1_3: end B moved from Bus2 to Bus3, following its name" }) {
		t.Errorf("log = %v", res.Report.Log)
	}
}

// The 118 conflict can be answered; the line then ends on the bus its name gives.
func TestFollowSampleName(t *testing.T) {
	c := parseSample(t, "118")
	a, err := Analyse(c, testPorts, testOptions)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Conflicts) != 1 || !a.Conflicts[0].CanFollow || len(a.Sources) != 28 {
		t.Fatalf("conflicts %v, sources %d", a.Conflicts, len(a.Sources))
	}
	opt := testOptions
	opt.Answers.FollowName = []string{a.Conflicts[0].Key}
	res, err := Build(parseSample(t, "118"), testPorts, opt)
	if err != nil {
		t.Fatal(err)
	}
	bus := map[int]string{}
	for _, e := range res.Diagram.Elements {
		if e.Class == model.ClassBusBarSection {
			for _, p := range e.Ports {
				bus[p.Node] = e.Name
			}
		}
	}
	for _, conn := range res.Diagram.Connectors {
		if conn.Name == "TL_57_56_1" {
			got := []string{bus[conn.From], bus[conn.To]}
			slices.Sort(got)
			if !slices.Equal(got, []string{"BUS56", "BUS57"}) {
				t.Errorf("joins %v", got)
			}
		}
	}
}
