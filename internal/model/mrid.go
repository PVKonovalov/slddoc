package model

import (
	"strings"

	"github.com/google/uuid"
)

// MRIDItem is one holder of an mRID several items share: its kind ("element", "connector" or "winding"), its index
// in that slice of the diagram (a winding: Index is its element's, Winding its own), its class (an element's class,
// a connector's kind) and name. NewMRID is the mRID it has after EnsureMRIDs.
type MRIDItem struct {
	Kind    string `json:"kind"`
	Index   int    `json:"index"`
	Winding int    `json:"winding,omitempty"`
	Class   string `json:"class,omitempty"`
	Name    string `json:"name,omitempty"`
	NewMRID string `json:"newMrid"`
}

// MRIDGroup is an mRID used by more than one item, its holders in diagram order.
type MRIDGroup struct {
	MRID  string     `json:"mrid"`
	Items []MRIDItem `json:"items"`
}

// NewMRID returns a new identity: a lower-case UUID version 7.
func NewMRID() string {
	return strings.ToLower(uuid.Must(uuid.NewV7()).String())
}

// CarriesMRID reports whether the element is equipment that gets an mRID: it has terminals or windings.
func CarriesMRID(e Element) bool { return len(e.Ports) > 0 || len(e.Windings) > 0 }

// ConnectorCarriesMRID reports whether the connector kind is equipment that gets an mRID.
func ConnectorCarriesMRID(k ConnectorKind) bool {
	switch k {
	case KindBusWork, KindOverheadLine, KindCableLine, KindLinkToObject:
		return true
	}
	return false
}

// mridSlots calls visit with a pointer to the mRID of every item of d that carries one, in diagram order, and a
// description of the item without NewMRID.
func mridSlots(d *Diagram, visit func(slot *string, it MRIDItem)) {
	for i := range d.Elements {
		e := &d.Elements[i]
		if !CarriesMRID(*e) {
			continue
		}
		visit(&e.MRID, MRIDItem{Kind: "element", Index: i, Class: string(e.Class), Name: e.Name})
		for w := range e.Windings {
			visit(&e.Windings[w].MRID, MRIDItem{Kind: "winding", Index: i, Winding: w, Class: string(e.Class), Name: e.Name})
		}
	}
	for i := range d.Connectors {
		c := &d.Connectors[i]
		if ConnectorCarriesMRID(c.Kind) {
			visit(&c.MRID, MRIDItem{Kind: "connector", Index: i, Class: string(c.Kind), Name: c.Name})
		}
	}
}

// DuplicateMRIDs lists the mRIDs held by more than one equipment item, connector or winding of d, in order of first
// appearance. Call it before EnsureMRIDs replaces the later holders' mRIDs.
func DuplicateMRIDs(d *Diagram) []MRIDGroup {
	byMRID := map[string][]MRIDItem{}
	var order []string
	mridSlots(d, func(slot *string, it MRIDItem) {
		if *slot == "" {
			return
		}
		if _, ok := byMRID[*slot]; !ok {
			order = append(order, *slot)
		}
		byMRID[*slot] = append(byMRID[*slot], it)
	})
	var out []MRIDGroup
	for _, m := range order {
		if len(byMRID[m]) > 1 {
			out = append(out, MRIDGroup{MRID: m, Items: byMRID[m]})
		}
	}
	return out
}

// FillNewMRIDs sets each item's NewMRID in groups (from DuplicateMRIDs) to the mRID it has in d now. Call it right
// after EnsureMRIDs, before anything adds or removes items.
func FillNewMRIDs(d *Diagram, groups []MRIDGroup) {
	for g := range groups {
		for k := range groups[g].Items {
			it := &groups[g].Items[k]
			switch it.Kind {
			case "element":
				it.NewMRID = d.Elements[it.Index].MRID
			case "winding":
				it.NewMRID = d.Elements[it.Index].Windings[it.Winding].MRID
			case "connector":
				it.NewMRID = d.Connectors[it.Index].MRID
			}
		}
	}
}

// EnsureMRIDs gives every equipment item (an element with terminals or windings), winding and equipment connector
// (BusWork, OverheadLine, CableLine, LinkToObject) without an mRID a new one, and a new one to each later holder of
// an mRID an earlier item already holds. An mRID that is present and unique is kept as it is, UUID or not. Returns
// whether anything changed.
func EnsureMRIDs(d *Diagram) bool {
	seen := map[string]bool{}
	changed := false
	mridSlots(d, func(slot *string, _ MRIDItem) {
		if *slot == "" || seen[*slot] {
			*slot = NewMRID()
			changed = true
		}
		seen[*slot] = true
	})
	return changed
}

// RenewMRIDs gives every equipment item, winding and equipment connector of d a new mRID and drops the CIM
// identities of its nodes, ports and line terminals, for a diagram copied to a new one: its equipment is not the
// original's.
func RenewMRIDs(d *Diagram) {
	for i := range d.Nodes {
		d.Nodes[i].MRID = ""
	}
	for i := range d.Elements {
		for p := range d.Elements[i].Ports {
			d.Elements[i].Ports[p].MRID = ""
		}
	}
	for i := range d.Connectors {
		d.Connectors[i].FromMRID, d.Connectors[i].ToMRID = "", ""
	}
	mridSlots(d, func(slot *string, _ MRIDItem) { *slot = NewMRID() })
}
