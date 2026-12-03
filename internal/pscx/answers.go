package pscx

import (
	"maps"
	"math"
	"slices"
	"strings"
)

// AsPlaced is the kind of a component drawn by its symbol alone: unconnected unless the port table knows it, its
// parameters kept as written.
const AsPlaced = "placed"

// Answers are the choices of an import that differ from the defaults. Keys are those of the Analysis.
type Answers struct {
	// Unknown maps a definition the port table lacks to the symbol to place it as.
	Unknown map[string]string `json:"unknown,omitempty"`
	// Remember lists the definitions of Unknown to keep in the configuration; Build ignores it.
	Remember []string `json:"remember,omitempty"`
	// SourceShape is the symbol of every source; Sources overrides it by source.
	SourceShape string            `json:"sourceShape,omitempty"`
	Sources     map[string]string `json:"sources,omitempty"`
	// Voltages gives buses of unknown voltage theirs, kV.
	Voltages map[string]float64 `json:"voltages,omitempty"`
	// FollowName lists the lines to connect as their names say rather than as drawn.
	FollowName []string `json:"followName,omitempty"`
	// Scale is the editor grid steps per PSCAD grid cell: 1 (also 0), 2 or 3.
	Scale   int  `json:"scale,omitempty"`
	NoNotes bool `json:"noNotes,omitempty"`
}

// Analysis is what an import would find and what it can ask about.
type Analysis struct {
	Name      string         `json:"name"`
	Frequency float64        `json:"frequency,omitempty"`
	Counts    map[string]int `json:"counts"`
	// Sizes are the page sizes at scales 1, 2 and 3.
	Sizes     [3]PageSize      `json:"sizes"`
	Buses     []AnalysisBus    `json:"buses"`
	Unknown   []AnalysisType   `json:"unknown"`
	Sources   []AnalysisSource `json:"sources"`
	Conflicts []AnalysisName   `json:"conflicts"`
	OpenEnds  []OpenEnd        `json:"openEnds"`
	Modules   []AnalysisModule `json:"modules"`
	// NotDrawn counts the components that are neither drawn nor asked about, by definition.
	NotDrawn map[string]int `json:"notDrawn"`
	Notes    int            `json:"notes"`
}

type PageSize struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type AnalysisBus struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Voltage is 0 when none was found.
	Voltage float64 `json:"voltage"`
}

type AnalysisType struct {
	Defn  string `json:"defn"`
	Count int    `json:"count"`
	// Shape is the symbol the mapping already places it as, "" to skip.
	Shape string `json:"shape,omitempty"`
}

type AnalysisSource struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Bus   string `json:"bus"`
	Shape string `json:"shape"`
}

type AnalysisName struct {
	Key        string `json:"key"`
	Line       string `json:"line"`
	NameBuses  [2]int `json:"nameBuses"`
	DrawnBuses [2]int `json:"drawnBuses"`
	// CanFollow says the buses the name gives exist.
	CanFollow bool `json:"canFollow"`
}

type AnalysisModule struct {
	Key  string `json:"key"`
	Defn string `json:"defn"`
}

// Analyse reads what Build with the default answers would find.
func Analyse(c *Case, table PortTable, opt Options) (*Analysis, error) {
	opt.Answers = Answers{}
	res, err := Build(c, table, opt)
	if err != nil {
		return nil, err
	}
	t := res.Topology
	a := &Analysis{Name: c.Name, Counts: map[string]int{"buses": len(t.Buses), "lines": len(t.Lines)},
		Buses: []AnalysisBus{}, Unknown: []AnalysisType{}, Sources: []AnalysisSource{}, Conflicts: []AnalysisName{},
		OpenEnds: res.Report.OpenEnds, Modules: []AnalysisModule{}, NotDrawn: map[string]int{}, Notes: len(t.canvas.Stickies)}
	if a.OpenEnds == nil {
		a.OpenEnds = []OpenEnd{}
	}
	if res.Diagram.Frequency != nil {
		a.Frequency = *res.Diagram.Frequency
	}
	b := &builder{c: c, t: t, opt: opt}
	for i := range a.Sizes {
		b.opt.Answers.Scale = i + 1
		b.d = res.Diagram
		w, h := b.pageSize()
		a.Sizes[i] = PageSize{Width: math.Ceil(w), Height: math.Ceil(h)}
	}
	for _, bus := range t.Buses {
		a.Buses = append(a.Buses, AnalysisBus{Key: bus.Wire.Key(), Name: bus.Name, Voltage: res.netKV[bus.Net]})
	}
	unknown := map[string]int{}
	for _, comp := range t.Components {
		m, mapped := opt.Mapping[comp.User.Defn]
		switch {
		case comp.Kind == KindUnknown:
			unknown[comp.User.Defn]++
		case comp.Kind == KindLibrary && mapped:
			a.Counts[m.Kind]++
			if m.Kind == AsSource {
				source := AnalysisSource{Key: comp.User.Key(), Name: comp.User.Params.Get("Name"), Shape: m.Shape}
				if p := comp.Port("P"); p != nil {
					source.Bus = strings.Join(t.BusNames(p.Net), ", ")
				}
				a.Sources = append(a.Sources, source)
			}
		default:
			a.NotDrawn[comp.User.Defn]++
		}
	}
	for _, defn := range slices.Sorted(maps.Keys(unknown)) {
		a.Unknown = append(a.Unknown, AnalysisType{Defn: defn, Count: unknown[defn], Shape: opt.Mapping[defn].Shape})
	}
	for _, conflict := range t.NameConflicts() {
		_, ok := b.namedEnds(conflict)
		a.Conflicts = append(a.Conflicts, AnalysisName{Key: conflict.Line.Key, Line: conflict.Line.Name,
			NameBuses: conflict.NameBuses, DrawnBuses: conflict.DrawnBuses, CanFollow: ok})
	}
	for _, m := range t.Flattened {
		a.Modules = append(a.Modules, AnalysisModule{Key: m.User.Key(), Defn: m.User.Defn})
	}
	return a, nil
}
