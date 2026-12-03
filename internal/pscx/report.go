package pscx

import (
	"fmt"
	"slices"

	"github.com/PVKonovalov/slddoc/internal/model"
)

// Report is the completeness report of an import: per item, which source parameters went into which field and which
// are kept only as written, and what the import has to say.
type Report struct {
	Items []*ReportItem `json:"items"`
	Log   []LogEntry    `json:"log"`
	// OpenEnds are the connections left open, with the item to look at.
	OpenEnds []OpenEnd `json:"openEnds"`
}

// OpenEnd is something that connects to nothing; ID is the item to show, 0 when it is not drawn.
type OpenEnd struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

// ReportItem is one imported item.
type ReportItem struct {
	ID      int       `json:"id"`
	Kind    string    `json:"kind"`
	Name    string    `json:"name,omitempty"`
	Mapped  []Mapped  `json:"mapped"`
	RawOnly []RawOnly `json:"rawOnly"`
	// Empty lists fields left unset for want of a usable value, with the reason in the log.
	Empty []string `json:"empty,omitempty"`
}

// Mapped is a source parameter and the field its value went into. Derived says the value follows from physical
// relations rather than a PSCAD formula; Assumption that the parameter's meaning is not confirmed.
type Mapped struct {
	Role       string `json:"role"`
	Defn       string `json:"defn"`
	Param      string `json:"param"`
	Field      string `json:"field"`
	Value      any    `json:"value"`
	Derived    bool   `json:"derived,omitempty"`
	Assumption bool   `json:"assumption,omitempty"`
}

// RawOnly is a parameter kept verbatim only.
type RawOnly struct {
	Role  string `json:"role"`
	Defn  string `json:"defn"`
	Param string `json:"param"`
	Value string `json:"value"`
}

// LogEntry is an import message; Level is "INFO" or "WARN".
type LogEntry struct {
	Level string `json:"level"`
	Text  string `json:"text"`
}

func (r *Report) item(id int, kind, name string) *ReportItem {
	it := &ReportItem{ID: id, Kind: kind, Name: name, Mapped: []Mapped{}, RawOnly: []RawOnly{}}
	r.Items = append(r.Items, it)
	return it
}

func (r *Report) log(level, format string, args ...any) {
	e := LogEntry{Level: level, Text: fmt.Sprintf(format, args...)}
	if !slices.Contains(r.Log, e) {
		r.Log = append(r.Log, e)
	}
}

func (r *Report) openEnd(id int, format string, args ...any) {
	text := fmt.Sprintf(format, args...)
	r.OpenEnds = append(r.OpenEnds, OpenEnd{ID: id, Text: text})
	r.warn("open end: %s", text)
}

func (r *Report) warn(format string, args ...any) { r.log("WARN", format, args...) }
func (r *Report) info(format string, args ...any) { r.log("INFO", format, args...) }

func (i *ReportItem) mapped(role, defn, param, field string, value any, derived bool) {
	i.Mapped = append(i.Mapped, Mapped{Role: role, Defn: defn, Param: param, Field: field, Value: value, Derived: derived})
}

// finish lists, for every item, the parameters of its source sets that no field took.
func (r *Report) finish(d *model.Diagram) {
	sources := map[int]*model.SourceParams{}
	for _, e := range d.Elements {
		sources[e.ID] = e.SourceParams
	}
	for _, c := range d.Connectors {
		sources[c.ID] = c.SourceParams
	}
	for _, l := range d.Labels {
		if l.SourceParams != nil {
			sources[l.ID] = l.SourceParams
		}
	}
	sources[0] = d.SourceParams
	r.Items = slices.DeleteFunc(r.Items, func(i *ReportItem) bool { return i.Kind == "note" && i.ID == 0 })
	r.Items = append(r.Items, &ReportItem{Kind: "diagram", Mapped: []Mapped{}, RawOnly: []RawOnly{}})
	for _, item := range r.Items {
		sp := sources[item.ID]
		if sp == nil {
			continue
		}
		for _, set := range sp.Sets {
			if set.Role == decisionRole {
				continue
			}
			for _, p := range set.Params {
				if !slices.ContainsFunc(item.Mapped, func(m Mapped) bool {
					return m.Role == set.Role && m.Defn == set.Defn && m.Param == p.Name
				}) {
					item.RawOnly = append(item.RawOnly, RawOnly{Role: set.Role, Defn: set.Defn, Param: p.Name, Value: p.Value})
				}
			}
		}
	}
}
