package model

import (
	"cmp"
	"slices"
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

// mridSlot is the mRID of one item of d that carries one, with the item's id (a winding: its element's, then its own
// number) that orders the holders of an mRID: ids only grow, so the lowest id is the original.
type mridSlot struct {
	slot *string
	id   int
	sub  int
	item MRIDItem
}

// mridSlots returns the mRID of every item of d that carries one, in ascending order of item id (a winding after its
// element; a tie keeps diagram order).
func mridSlots(d *Diagram) []mridSlot {
	var out []mridSlot
	for i := range d.Elements {
		e := &d.Elements[i]
		if !CarriesMRID(*e) {
			continue
		}
		out = append(out, mridSlot{&e.MRID, e.ID, 0, MRIDItem{Kind: "element", Index: i, Class: string(e.Class), Name: e.Name}})
		for w := range e.Windings {
			if e.Class == ClassAcDcConverter { // its "windings" only hold the voltage class of each terminal
				break
			}
			out = append(out, mridSlot{&e.Windings[w].MRID, e.ID, w + 1,
				MRIDItem{Kind: "winding", Index: i, Winding: w, Class: string(e.Class), Name: e.Name}})
		}
	}
	for i := range d.Connectors {
		c := &d.Connectors[i]
		if ConnectorCarriesMRID(c.Kind) {
			out = append(out, mridSlot{&c.MRID, c.ID, 0, MRIDItem{Kind: "connector", Index: i, Class: string(c.Kind), Name: c.Name}})
		}
	}
	slices.SortStableFunc(out, func(a, b mridSlot) int {
		if a.id != b.id {
			return cmp.Compare(a.id, b.id)
		}
		return cmp.Compare(a.sub, b.sub)
	})
	return out
}

// DuplicateMRIDs lists the mRIDs held by more than one equipment item, connector or winding of d, each group's
// holders in ascending order of item id: the first, the lowest id, is the original and keeps it under EnsureMRIDs.
// Call it before EnsureMRIDs.
func DuplicateMRIDs(d *Diagram) []MRIDGroup {
	byMRID := map[string][]MRIDItem{}
	var order []string
	for _, s := range mridSlots(d) {
		if *s.slot == "" {
			continue
		}
		if _, ok := byMRID[*s.slot]; !ok {
			order = append(order, *s.slot)
		}
		byMRID[*s.slot] = append(byMRID[*s.slot], s.item)
	}
	var out []MRIDGroup
	for _, m := range order {
		if len(byMRID[m]) > 1 {
			out = append(out, MRIDGroup{MRID: m, Items: byMRID[m]})
		}
	}
	return out
}

// HeldMRID is an mRID held by an equipment item, winding or equipment connector of a diagram.
type HeldMRID struct {
	MRID string `json:"mrid"`
	MRIDItem
}

// HeldMRIDs lists every mRID d's equipment items, windings and equipment connectors hold, in ascending order of item
// id, each with its holder (NewMRID empty).
func HeldMRIDs(d *Diagram) []HeldMRID {
	var out []HeldMRID
	for _, s := range mridSlots(d) {
		if *s.slot != "" {
			out = append(out, HeldMRID{*s.slot, s.item})
		}
	}
	return out
}

// MissingMRIDs lists the equipment items, windings and equipment connectors of d that have no mRID.
func MissingMRIDs(d *Diagram) []MRIDItem {
	var out []MRIDItem
	for _, s := range mridSlots(d) {
		if *s.slot == "" {
			out = append(out, s.item)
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
// (BusWork, OverheadLine, CableLine, LinkToObject) without an mRID a new one, and a new one to each holder of an
// mRID except the one with the lowest id (the original; the others are copies). An mRID that is present and unique is
// kept as it is, UUID or not. The editor calls it only where the diagram goes to the client afterwards (open,
// import), never on save: an mRID is an item's primary key and the client has to know it. Returns whether anything
// changed.
func EnsureMRIDs(d *Diagram) bool {
	seen := map[string]bool{}
	changed := false
	for _, s := range mridSlots(d) {
		if *s.slot == "" || seen[*s.slot] {
			*s.slot = NewMRID()
			changed = true
		}
		seen[*s.slot] = true
	}
	return changed
}

// RenewMRIDs gives every equipment item, winding and equipment connector of d a new mRID and drops the CIM
// identities of its nodes, ports and line terminals, and forgets the recorded mRID changes, for a diagram copied to a
// new one: its equipment is not the original's.
func RenewMRIDs(d *Diagram) {
	// The copy's equipment is not the original's: the original's deliberate changes don't describe it.
	d.MRIDChanges = nil
	for i := range d.History {
		d.History[i].MRIDChanges = nil
	}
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
	for _, s := range mridSlots(d) {
		*s.slot = NewMRID()
	}
}
