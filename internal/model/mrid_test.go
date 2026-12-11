package model

import (
	"regexp"
	"testing"
)

var uuidV7 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func mridDiagram() *Diagram {
	return &Diagram{
		Elements: []Element{
			{ID: 1, Class: ClassBreaker, Ports: []Port{{Name: "1"}, {Name: "2"}}},
			{ID: 2, Class: ClassPowerTransformer, Ports: []Port{{Name: "1"}}, Windings: []TransformerWinding{{}, {}}},
			{ID: 3, Class: ClassRectangle},
		},
		Connectors: []Connector{
			{ID: 4, Kind: KindBusWork},
			{ID: 5, Kind: KindCableLine},
			{ID: 6, Kind: KindBusbarWire},
		},
		Labels: []Label{{ID: 7, Text: "x"}},
	}
}

func TestEnsureMRIDsBackfill(t *testing.T) {
	d := mridDiagram()
	if !EnsureMRIDs(d) {
		t.Fatal("EnsureMRIDs reported no change")
	}
	for _, m := range []string{d.Elements[0].MRID, d.Elements[1].MRID, d.Elements[1].Windings[0].MRID,
		d.Elements[1].Windings[1].MRID, d.Connectors[0].MRID, d.Connectors[1].MRID} {
		if !uuidV7.MatchString(m) {
			t.Errorf("mrid %q is not a lower-case UUID v7", m)
		}
	}
	if d.Elements[2].MRID != "" || d.Connectors[2].MRID != "" || d.Elements[0].Ports[0].MRID != "" {
		t.Error("a decorative shape, a busbar wire and a port must get no mRID")
	}
	if len(DuplicateMRIDs(d)) != 0 {
		t.Error("fresh mRIDs must be distinct")
	}
	if EnsureMRIDs(d) {
		t.Error("a second EnsureMRIDs should change nothing")
	}
}

func TestEnsureMRIDsKeepsExisting(t *testing.T) {
	d := mridDiagram()
	d.Elements[0].MRID = "_not-a-uuid"
	d.Connectors[0].MRID = "abc"
	EnsureMRIDs(d)
	if d.Elements[0].MRID != "_not-a-uuid" || d.Connectors[0].MRID != "abc" {
		t.Errorf("existing mRIDs were replaced: %q %q", d.Elements[0].MRID, d.Connectors[0].MRID)
	}
}

func TestDuplicateMRIDs(t *testing.T) {
	d := mridDiagram()
	d.Elements[0].MRID = "same"
	d.Elements[1].Windings = []TransformerWinding{{MRID: "same"}, {}}
	d.Connectors[1].MRID = "same"
	groups := DuplicateMRIDs(d)
	if len(groups) != 1 || len(groups[0].Items) != 3 {
		t.Fatalf("groups = %+v, want one group with three holders", groups)
	}
	EnsureMRIDs(d)
	FillNewMRIDs(d, groups)
	it := groups[0].Items
	if it[0].NewMRID != "same" || it[1].NewMRID == "same" || it[2].NewMRID == "same" || it[1].NewMRID == it[2].NewMRID {
		t.Errorf("items = %+v, want the first holder to keep its mRID and the others new distinct ones", it)
	}
	if it[1].Kind != "winding" || it[2].Kind != "connector" {
		t.Errorf("items = %+v", it)
	}
}

func TestRenewMRIDs(t *testing.T) {
	d := mridDiagram()
	d.Nodes = []Node{{ID: 8, MRID: "n"}}
	d.Elements[0].Ports[0].MRID = "t"
	d.Connectors[1].FromMRID = "f"
	EnsureMRIDs(d)
	old := d.Elements[0].MRID
	oldConn := d.Connectors[0].MRID
	d.History = []Revision{{MRIDChanges: []MRIDChange{{Item: 1, From: "a", To: "b"}}}}
	d.MRIDChanges = []MRIDChange{{Item: 1, To: "c"}}
	RenewMRIDs(d)
	if len(d.History[0].MRIDChanges) != 0 || len(d.MRIDChanges) != 0 {
		t.Error("a copy must not keep the original's recorded mRID changes")
	}
	if d.Elements[0].MRID == old || d.Connectors[0].MRID == oldConn || !uuidV7.MatchString(d.Elements[0].MRID) {
		t.Error("mRIDs were not renewed")
	}
	if d.Nodes[0].MRID != "" || d.Elements[0].Ports[0].MRID != "" || d.Connectors[1].FromMRID != "" {
		t.Error("CIM identities of nodes, ports and terminals must be dropped")
	}
	if len(DuplicateMRIDs(d)) != 0 {
		t.Error("renewed mRIDs must be distinct")
	}
}

// TestEnsureMRIDsLowestIDKeeps: ids only grow, so of two holders of an mRID the lower id is the original and keeps
// it, wherever the items stand in the file.
func TestEnsureMRIDsLowestIDKeeps(t *testing.T) {
	d := &Diagram{Elements: []Element{
		{ID: 9, Class: ClassBreaker, MRID: "same", Ports: []Port{{Name: "1"}}},
		{ID: 3, Class: ClassBreaker, MRID: "same", Ports: []Port{{Name: "1"}}},
	}, Connectors: []Connector{{ID: 5, Kind: KindBusWork, MRID: "same"}}}
	groups := DuplicateMRIDs(d)
	if len(groups) != 1 || groups[0].Items[0].Index != 1 {
		t.Fatalf("groups = %+v, want the element with id 3 listed first", groups)
	}
	EnsureMRIDs(d)
	FillNewMRIDs(d, groups)
	if d.Elements[1].MRID != "same" || d.Elements[0].MRID == "same" || d.Connectors[0].MRID == "same" {
		t.Errorf("mRIDs: id9 %q, id3 %q, id5 %q; want id 3 to keep it", d.Elements[0].MRID, d.Elements[1].MRID, d.Connectors[0].MRID)
	}
}

func TestMissingMRIDs(t *testing.T) {
	d := mridDiagram()
	if got := MissingMRIDs(d); len(got) != 6 {
		t.Errorf("missing = %+v, want 2 elements, 2 windings and 2 connectors", got)
	}
	EnsureMRIDs(d)
	if got := MissingMRIDs(d); len(got) != 0 {
		t.Errorf("missing after EnsureMRIDs = %+v", got)
	}
}

func TestHeldMRIDs(t *testing.T) {
	d := mridDiagram()
	d.Elements[0].MRID = "a"
	d.Connectors[0].MRID = "c"
	got := HeldMRIDs(d)
	if len(got) != 2 || got[0].MRID != "a" || got[0].Kind != "element" || got[1].MRID != "c" || got[1].Kind != "connector" {
		t.Errorf("HeldMRIDs = %+v", got)
	}
}
