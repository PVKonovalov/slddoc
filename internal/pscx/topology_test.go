package pscx

import (
	"errors"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var testPorts = PortTable{
	"master:xfmr-3p2w":  {Ports: map[string][]int{"W1": {-54, 0}, "W2": {36, 0}, "N": {0, 36}}, Signals: map[string][]int{"Tap": {-54, -54}}},
	"master:source3":    {Ports: map[string][]int{"P": {36, 0}, "N": {-36, 0}}},
	"master:source_3":   {Ports: map[string][]int{"P": {36, 0}}},
	"master:fixed_load": {Ports: map[string][]int{"P": {0, -18}}},
	"master:capacitor":  {Ports: map[string][]int{"A": {36, 0}, "B": {-18, 0}}},
	"master:ground":     {Ports: map[string][]int{"G": {0, 0}}, Ground: true},
	"master:multimeter": {Ports: map[string][]int{"A": {-18, 0}, "B": {18, 0}}, PassThrough: true},
	"master:const":      {Signals: map[string][]int{"Out": {0, 0}}},
	"master:annotation": {},
}

func load(t *testing.T, bus string) *Topology {
	t.Helper()
	f, err := os.Open("testdata/ieee_" + bus + "_bus.pscx")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	c, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	top, err := Connect(c, testPorts)
	if err != nil {
		t.Fatal(err)
	}
	return top
}

// busNumber returns the number ending the name of the net's only bus, 0 without one.
func busNumber(top *Topology, net int) int {
	names := top.BusNames(net)
	if len(names) != 1 {
		return 0
	}
	n, _ := strconv.Atoi(trailing.FindString(names[0]))
	return n
}

func components(top *Topology, defns ...string) []*Component {
	var out []*Component
	for _, c := range top.Components {
		if slices.Contains(defns, c.User.Defn) {
			out = append(out, c)
		}
	}
	return out
}

var cases = []struct {
	bus                                string
	lines, loads, sources, conflicting int
	transformers                       [][2]int
	// load is the technical note's P [pu on 100 MVA] by bus.
	load map[int]float64
}{
	{"09", 6, 3, 3, 0, [][2]int{{1, 4}, {2, 7}, {3, 9}}, map[int]float64{5: 1.25, 6: 0.90, 8: 1.00}},
	{"30", 37, 21, 6, 0, [][2]int{{6, 9}, {6, 10}, {4, 12}, {27, 28}}, map[int]float64{
		2: 0.217, 3: 0.024, 4: 0.076, 5: 0.942, 7: 0.228, 8: 0.300, 10: 0.058, 12: 0.112, 14: 0.062, 15: 0.082, 16: 0.035,
		17: 0.090, 18: 0.032, 19: 0.095, 20: 0.022, 21: 0.175, 23: 0.032, 24: 0.087, 26: 0.035, 29: 0.024, 30: 0.106}},
	{"39", 34, 19, 10, 0, [][2]int{{2, 30}, {6, 31}, {10, 32}, {11, 12}, {12, 13}, {19, 20}, {19, 33}, {20, 34}, {22, 35}, {23, 36}, {25, 37}, {29, 38}}, map[int]float64{
		3: 3.220, 4: 5.000, 7: 2.338, 8: 5.220, 12: 0.075, 15: 3.200, 16: 3.294, 18: 1.580, 20: 6.800, 21: 2.740,
		23: 2.475, 24: 3.086, 25: 2.240, 26: 1.390, 27: 2.810, 28: 2.060, 29: 2.835, 31: 0.092, 39: 11.04}},
	{"118", 172, 91, 28, 1, [][2]int{{5, 8}, {25, 26}, {17, 30}, {37, 38}, {59, 63}, {61, 64}, {65, 66}, {68, 69}, {80, 81}}, map[int]float64{
		1: 0.5414, 3: 0.4140, 2: 0.2123, 117: 0.2123, 12: 0.4989, 11: 0.7431, 16: 0.2654, 18: 0.6369, 20: 0.1911,
		21: 0.1486, 22: 0.1062, 23: 0.0743, 70: 0.6600, 74: 0.6800, 75: 0.4700, 118: 0.3300, 76: 0.6800, 78: 0.7100, 79: 0.3900}},
}

func TestSampleTopology(t *testing.T) {
	for _, tc := range cases {
		t.Run(tc.bus, func(t *testing.T) {
			top := load(t, tc.bus)
			if len(top.Unknown) != 0 {
				t.Errorf("unknown components: %v", top.Unknown)
			}

			if len(top.Lines) != tc.lines {
				t.Errorf("lines = %d, want %d", len(top.Lines), tc.lines)
			}
			for _, l := range top.Lines {
				if busNumber(top, l.Ends[0].Net) == 0 || busNumber(top, l.Ends[1].Net) == 0 {
					t.Errorf("line %s does not join two buses", l.Name)
				}
				if l.Row == nil {
					t.Errorf("line %s has no definition", l.Name)
				}
			}
			conflicts := top.NameConflicts()
			if len(conflicts) != tc.conflicting {
				for _, c := range conflicts {
					t.Logf("conflict %s drawn %v", c.Line.Name, c.DrawnBuses)
				}
				t.Errorf("name conflicts = %d, want %d", len(conflicts), tc.conflicting)
			}

			var pairs [][2]int
			for _, c := range components(top, "master:xfmr-3p2w") {
				a, b := busNumber(top, c.Port("W1").Net), busNumber(top, c.Port("W2").Net)
				pairs = append(pairs, [2]int{min(a, b), max(a, b)})
				if !top.Nets[c.Port("N").Net-1].Grounded {
					t.Errorf("transformer %d-%d neutral is not grounded", a, b)
				}
			}
			compare := func(a, b [2]int) int { return slices.Compare(a[:], b[:]) }
			slices.SortFunc(pairs, compare)
			want := slices.Clone(tc.transformers)
			slices.SortFunc(want, compare)
			if !slices.Equal(pairs, want) {
				t.Errorf("transformers = %v, want %v", pairs, want)
			}

			loads := components(top, "master:fixed_load")
			if len(loads) != tc.loads {
				t.Errorf("loads = %d, want %d", len(loads), tc.loads)
			}
			found := map[int]bool{}
			for _, c := range loads {
				bus := busNumber(top, c.Port("P").Net)
				if bus == 0 {
					t.Errorf("load at %v is on no bus", c.Port("P").At)
					continue
				}
				if p, listed := tc.load[bus]; listed {
					po, err := ParseQuantity(c.User.Params.Get("PO"))
					if err != nil {
						t.Fatal(err)
					}
					if math.Abs(p*100/3-po.Value) > 0.05 {
						t.Errorf("load on bus %d: PO %g, note %g pu", bus, po.Value, p)
					}
					found[bus] = true
				}
			}
			if len(found) != len(tc.load) {
				t.Errorf("listed loads found = %d, want %d", len(found), len(tc.load))
			}

			sources := components(top, "master:source3", "master:source_3")
			if len(sources) != tc.sources {
				t.Errorf("sources = %d, want %d", len(sources), tc.sources)
			}
			for _, c := range sources {
				if busNumber(top, c.Port("P").Net) == 0 {
					t.Errorf("source at %v is on no bus", c.Port("P").At)
				}
			}
		})
	}
}

func TestSampleDetails(t *testing.T) {
	top := load(t, "118")
	c := top.NameConflicts()
	if len(c) != 1 || c[0].Line.Name != "TL_57_56_1" || min(c[0].DrawnBuses[0], c[0].DrawnBuses[1]) != 54 {
		t.Fatalf("118 conflicts = %+v", c)
	}

	top = load(t, "30")
	var coupled []string
	for _, l := range top.Lines {
		if l.Coupled {
			coupled = append(coupled, l.Name)
		}
	}
	if !slices.Equal(coupled, []string{"T21_22"}) {
		t.Errorf("coupled PI lines = %v", coupled)
	}
	if len(top.Modules) != 1 {
		t.Errorf("portless modules = %d, want 1", len(top.Modules))
	}
}

// Connected tap constants carry the IEEE ratios; the three the 39 sample leaves unconnected are reported as such.
func TestTaps(t *testing.T) {
	type ratios = map[[2]int]float64
	for _, tc := range []struct {
		bus                     string
		connected, disconnected ratios
	}{
		{"09", ratios{{1, 4}: 1, {2, 7}: 1, {3, 9}: 1}, ratios{}},
		{"30", ratios{{6, 9}: 0.978, {6, 10}: 0.969, {4, 12}: 0.932, {27, 28}: 0.968}, ratios{}},
		{"39", ratios{{2, 30}: 1.025, {10, 32}: 1.07, {19, 20}: 1.06, {19, 33}: 1.07, {20, 34}: 1.009, {22, 35}: 1.025,
			{23, 36}: 1.0, {25, 37}: 1.025, {29, 38}: 1.025}, ratios{{11, 12}: 1.006, {12, 13}: 1.006, {6, 31}: 0.8571}},
		{"118", ratios{}, ratios{}},
	} {
		top := load(t, tc.bus)
		connected, disconnected := ratios{}, ratios{}
		for _, tap := range top.Taps {
			a, b := busNumber(top, tap.Transformer.Port("W1").Net), busNumber(top, tap.Transformer.Port("W2").Net)
			v, err := ParseQuantity(tap.Const.User.Params.Get("Value"))
			if err != nil {
				t.Fatal(err)
			}
			into := disconnected
			if tap.Connected {
				into = connected
			}
			into[[2]int{min(a, b), max(a, b)}] = v.Value
		}
		if !maps.Equal(connected, tc.connected) {
			t.Errorf("%s connected = %v, want %v", tc.bus, connected, tc.connected)
		}
		if !maps.Equal(disconnected, tc.disconnected) {
			t.Errorf("%s unconnected = %v, want %v", tc.bus, disconnected, tc.disconnected)
		}
	}
}

func TestOrient(t *testing.T) {
	p := Point{2, 1}
	want := []Point{{2, 1}, {-1, 2}, {-2, -1}, {1, -2}, {-2, 1}, {-1, -2}, {2, -1}, {1, 2}}
	for o, w := range want {
		if got := Orient(p, o); got != w {
			t.Errorf("Orient(%v, %d) = %v, want %v", p, o, got, w)
		}
	}
}

func TestUnknownComponentAndSignalWire(t *testing.T) {
	const doc = `<project name="p"><definitions><Definition classid="UserCmpDefn" name="Main"><schematic>
	  <Wire classid="Bus" x="0" y="0"><vertex x="0" y="0"/><vertex x="180" y="0"/><paramlist><param name="Name" value="B1"/></paramlist></Wire>
	  <Wire classid="WireOrthogonal" x="90" y="-36"><vertex x="0" y="0"/><vertex x="0" y="72"/></Wire>
	  <User defn="master:const" x="90" y="-36" orient="0"/>
	  <User defn="master:fixed_load" x="90" y="54" orient="0"/>
	  <User defn="master:breaker" x="18" y="18" orient="0"/>
	</schematic></Definition></definitions></project>`
	c, err := Parse(strings.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}
	top, err := Connect(c, testPorts)
	if err != nil {
		t.Fatal(err)
	}
	if top.Unknown["master:breaker"] != 1 {
		t.Errorf("unknown = %v", top.Unknown)
	}
	load := components(top, "master:fixed_load")[0].Port("P")
	if len(top.BusNames(load.Net)) != 0 || !load.Open {
		t.Errorf("a signal wire crossing a bus connected: %+v", load)
	}
}

func TestNoMain(t *testing.T) {
	c, err := Parse(strings.NewReader(`<project name="p"><definitions/></project>`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Connect(c, testPorts); !errors.Is(err, ErrNoMain) {
		t.Errorf("err = %v, want ErrNoMain", err)
	}
}

func TestParseQuantity(t *testing.T) {
	for _, tc := range []struct {
		in, to string
		want   float64
	}{
		{"100.0 [MVA]", "VA", 1e8}, {"230 [kV]", "V", 230e3}, {".6861e-7 [pu/m]", "pu/m", 6.861e-8},
		{"345.00", "kV", 345}, {"2.0 [%]", "pu", 0.02}, {"0.001 [km]", "m", 1}, {"5.014 [uF]", "F", 5.014e-6},
	} {
		q, err := ParseQuantity(tc.in)
		if err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}
		got, err := q.In(tc.to)
		if err != nil || math.Abs(got-tc.want) > 1e-12*math.Abs(tc.want) {
			t.Errorf("%q in %s = %v, %v; want %v", tc.in, tc.to, got, err, tc.want)
		}
	}
	for _, bad := range []string{"#NaN", "", "len*2", "5 [furlong]", "dim (10,10)"} {
		if _, err := ParseQuantity(bad); err == nil {
			t.Errorf("%q parsed", bad)
		}
	}
	if _, err := (Quantity{Value: 1, Unit: "kV"}).In("MVA"); err == nil {
		t.Error("kV converted to MVA")
	}
}

func TestPortTableValidate(t *testing.T) {
	if err := testPorts.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string]PortTable{
		"no library":      {"x": {}},
		"one coordinate":  {"m:x": {Ports: map[string][]int{"A": {1}}}},
		"signal and port": {"m:x": {Ports: map[string][]int{"A": {0, 0}}, Signals: map[string][]int{"A": {0, 0}}}},
		"pass through":    {"m:x": {Ports: map[string][]int{"A": {0, 0}}, PassThrough: true}},
		"ground":          {"m:x": {Ground: true}},
	} {
		if bad.Validate() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
