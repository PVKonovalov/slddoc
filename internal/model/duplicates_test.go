package model

import "testing"

func TestDuplicateIDs(t *testing.T) {
	d := &Diagram{
		Elements:   []Element{{ID: 5, Class: ClassBreaker, Name: "QF1"}, {ID: 5, Class: ClassBusBarSection}, {ID: 6}},
		Connectors: []Connector{{ID: 5, Kind: KindBusWork}},
		Labels:     []Label{{ID: 0, Text: "a"}, {ID: 0, Text: "b"}},
	}
	groups := DuplicateIDs(d)
	if len(groups) != 1 || groups[0].ID != 5 || len(groups[0].Items) != 3 {
		t.Fatalf("groups = %+v, want one group of id 5 with three holders (unset ids 0 are not duplicates)", groups)
	}
	AssignUniqueIDs(d, 100)
	FillNewIDs(d, groups)
	seen := map[int]bool{}
	for _, it := range groups[0].Items {
		if it.NewID == 0 || seen[it.NewID] {
			t.Errorf("items = %+v, want distinct new ids", groups[0].Items)
		}
		seen[it.NewID] = true
	}
	if groups[0].Items[0].NewID != 5 || groups[0].Items[0].Name != "QF1" || groups[0].Items[2].Class != "BusWork" {
		t.Errorf("items = %+v, want the first holder to keep 5", groups[0].Items)
	}
}
