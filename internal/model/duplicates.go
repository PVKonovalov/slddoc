package model

import "sort"

// DuplicateItem is one holder of an id several items share: its kind ("element", "connector", "label",
// "digitalDevice" or "barInstrument"), its index in that slice of the diagram, its class (an element's class, a
// connector's kind) and name (a label's text). NewID is the id it has after EnsureIDs.
type DuplicateItem struct {
	Kind  string `json:"kind"`
	Index int    `json:"index"`
	Class string `json:"class,omitempty"`
	Name  string `json:"name,omitempty"`
	NewID int    `json:"newId"`
}

// DuplicateGroup is an id used by more than one item, its holders in diagram order.
type DuplicateGroup struct {
	ID    int             `json:"id"`
	Items []DuplicateItem `json:"items"`
}

// DuplicateIDs lists the ids (not 0, which means unset) held by more than one element, connector, label, digital
// device or bar instrument of d, in ascending id order. Call it before EnsureIDs renumbers them.
func DuplicateIDs(d *Diagram) []DuplicateGroup {
	byID := map[int][]DuplicateItem{}
	add := func(id int, it DuplicateItem) {
		if id != 0 {
			byID[id] = append(byID[id], it)
		}
	}
	for i, e := range d.Elements {
		add(e.ID, DuplicateItem{Kind: "element", Index: i, Class: string(e.Class), Name: e.Name})
	}
	for i, c := range d.Connectors {
		add(c.ID, DuplicateItem{Kind: "connector", Index: i, Class: string(c.Kind), Name: c.Name})
	}
	for i, l := range d.Labels {
		add(l.ID, DuplicateItem{Kind: "label", Index: i, Name: l.Text})
	}
	for i, dd := range d.DigitalDevices {
		add(dd.ID, DuplicateItem{Kind: "digitalDevice", Index: i, Name: dd.Name})
	}
	for i, b := range d.BarInstruments {
		add(b.ID, DuplicateItem{Kind: "barInstrument", Index: i, Name: b.Name})
	}
	var out []DuplicateGroup
	for id, items := range byID {
		if len(items) > 1 {
			out = append(out, DuplicateGroup{ID: id, Items: items})
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].ID < out[b].ID })
	return out
}

// FillNewIDs sets each item's NewID in groups (from DuplicateIDs) to the id it has in d now. Call it right after
// AssignUniqueIDs or EnsureIDs, before anything adds or removes items.
func FillNewIDs(d *Diagram, groups []DuplicateGroup) {
	for g := range groups {
		for k := range groups[g].Items {
			it := &groups[g].Items[k]
			switch it.Kind {
			case "element":
				it.NewID = d.Elements[it.Index].ID
			case "connector":
				it.NewID = d.Connectors[it.Index].ID
			case "label":
				it.NewID = d.Labels[it.Index].ID
			case "digitalDevice":
				it.NewID = d.DigitalDevices[it.Index].ID
			case "barInstrument":
				it.NewID = d.BarInstruments[it.Index].ID
			}
		}
	}
}
