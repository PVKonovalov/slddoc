package model

import "testing"

func breaker(id int, name string, fn int) Element {
	return Element{ID: id, Class: ClassBreaker, Name: name, Function: fn, Ports: []Port{{Name: "1"}, {Name: "2"}}}
}

func TestNameKey(t *testing.T) {
	for _, tc := range [][2]string{
		{"  QF  1 ", "qf 1"},
		{"В-10", "b-10"},
		{"B-10", "b-10"},
		{"КМ1", "km1"},
		{"Ж1", "ж1"},
	} {
		if got := NameKey(tc[0]); got != tc[1] {
			t.Errorf("NameKey(%q) = %q, want %q", tc[0], got, tc[1])
		}
	}
	if NameKey("В-10") != NameKey("b-10") {
		t.Error("a Cyrillic and a Latin spelling must share a key")
	}
}

func TestConvertAlphabets(t *testing.T) {
	if l, ok := ToLatin("В-10А"); !ok || l != "B-10A" {
		t.Errorf("ToLatin = %q %v", l, ok)
	}
	if _, ok := ToLatin("Ж-1"); ok {
		t.Error("a letter without a lookalike must make ToLatin fail")
	}
	if c, ok := ToCyrillic("B-10A"); !ok || c != "В-10А" {
		t.Errorf("ToCyrillic = %q %v", c, ok)
	}
	if _, ok := ToCyrillic("Q1"); ok {
		t.Error("a Latin letter without a lookalike must make ToCyrillic fail")
	}
	if !MixesAlphabets("В-10B") || MixesAlphabets("B-10") || MixesAlphabets("В-10") {
		t.Error("MixesAlphabets")
	}
}

func TestCheckNames(t *testing.T) {
	d := &Diagram{
		Functions: []Function{{ID: 1, Kind: "bay", Code: "H", Number: 1}, {ID: 2, Kind: "bay", Code: "H", Number: 2}},
		Elements: []Element{
			breaker(1, "QF1", 1), breaker(2, "qf1 ", 1), // duplicate in bay 1 (case, spaces)
			breaker(3, "QF1", 2),                       // same name in another bay: fine
			breaker(4, "КМ1", 0), breaker(5, "KM1", 0), // Cyrillic/Latin lookalikes in no function
			breaker(6, "", 2),    // unnamed
			breaker(7, "Q7В", 2), // mixes alphabets, no duplicate
			{ID: 8, Class: ClassBreaker, Name: "QF1", Function: 1}, // no ports: not equipment
		},
		Connectors: []Connector{
			{ID: 20, Kind: KindOverheadLine, Name: "L1"}, {ID: 21, Kind: KindCableLine, Name: "l1"},
			{ID: 22, Kind: KindBusWork, Name: "L1"}, {ID: 23, Kind: KindBusWork, Name: "L1"},
		},
	}
	rep := CheckNames(d, NameOptions{})
	if len(rep.Conflicts) != 3 {
		t.Fatalf("conflicts = %+v", rep.Conflicts)
	}
	byScope := map[string]NameConflict{}
	for _, c := range rep.Conflicts {
		byScope[c.Scope] = c
	}
	if c := byScope[NameScopeFunction]; c.Function != 1 || len(c.Items) != 2 || c.Items[0].ID != 1 || c.Designation == "" {
		t.Errorf("bay conflict = %+v", c)
	}
	if c := byScope[NameScopeDiagram]; len(c.Items) != 2 || c.Items[0].Name != "КМ1" {
		t.Errorf("diagram conflict = %+v", c)
	}
	if c := byScope[NameScopeLines]; len(c.Items) != 2 || c.Items[0].Kind != "connector" {
		t.Errorf("lines conflict = %+v", c)
	}
	if len(rep.Unnamed) != 3 || rep.Unnamed[0].ID != 6 || rep.Unnamed[1].Kind != "function" {
		t.Errorf("unnamed = %+v", rep.Unnamed)
	}
	// КМ1 and Q7В: the first is all Cyrillic, so only the second mixes.
	if len(rep.Mixed) != 1 || rep.Mixed[0].Item.ID != 7 || rep.Mixed[0].Latin != "Q7B" || rep.Mixed[0].Cyrillic != "" {
		t.Errorf("mixed = %+v", rep.Mixed)
	}
}

func TestCheckNamesWithoutFunctions(t *testing.T) {
	d := &Diagram{Elements: []Element{breaker(1, "A", 0), breaker(2, "A", 0), breaker(3, "A", 9)}}
	rep := CheckNames(d, NameOptions{})
	if len(rep.Conflicts) != 1 || len(rep.Conflicts[0].Items) != 3 || rep.Conflicts[0].Scope != NameScopeDiagram {
		t.Errorf("a function id that doesn't exist counts as none: %+v", rep.Conflicts)
	}
}

func TestCheckNamesMismatchedConnection(t *testing.T) {
	d := &Diagram{
		Functions: []Function{{ID: 1, Kind: FunctionVoltageLevel, Code: "E", Number: 1}, {ID: 2, Parent: 1, Kind: "outgoingFeeder", Code: "H", Number: 5, Digits: 2}},
		Elements: []Element{
			breaker(10, "=E1=H05-QA1", 2), // matches
			breaker(11, "=E1=H03-QA1", 2), // moved with its name kept
			breaker(12, "QF7", 2),         // not designated: never a mismatch
			breaker(13, "=E1=H03-QA2", 0), // in no connection: nothing to compare with
		},
	}
	rep := CheckNames(d, NameOptions{})
	if len(rep.Mismatched) != 1 || rep.Mismatched[0].Item.ID != 11 || rep.Mismatched[0].Expected != "=E1=H05" {
		t.Errorf("mismatched = %+v", rep.Mismatched)
	}
	if !DesignationMatches("=E1=H05-QA1", "=E1=H05") || DesignationMatches("=E1=H050-QA1", "=E1=H05") {
		t.Error("DesignationMatches must compare whole segments")
	}
}

func TestCheckNamesSkipShapes(t *testing.T) {
	d := &Diagram{Elements: []Element{
		breaker(1, "", 0), breaker(2, "J", 0), breaker(3, "J", 0),
		{ID: 4, Class: ClassJunctionPoint, Shape: "7", Name: "", Ports: []Port{{Name: "1"}}},
		{ID: 5, Class: ClassJunctionPoint, Shape: "7", Name: "J", Ports: []Port{{Name: "1"}}},
	}}
	if rep := CheckNames(d, NameOptions{}); len(rep.Unnamed) != 2 || len(rep.Conflicts) != 1 || len(rep.Conflicts[0].Items) != 3 {
		t.Errorf("no skip: unnamed %d, conflicts %+v", len(rep.Unnamed), rep.Conflicts)
	}
	rep := CheckNames(d, NameOptions{Skip: []string{"7"}})
	if len(rep.Unnamed) != 1 || rep.Unnamed[0].ID != 1 || len(rep.Conflicts) != 1 || len(rep.Conflicts[0].Items) != 2 {
		t.Errorf("skip shape 7: unnamed %+v, conflicts %+v", rep.Unnamed, rep.Conflicts)
	}
}

func TestCheckNamesGlobal(t *testing.T) {
	d := &Diagram{
		Functions: []Function{{ID: 1, Kind: "bay", Code: "H", Number: 1}, {ID: 2, Kind: "bay", Code: "H", Number: 2}},
		Elements: []Element{
			breaker(1, "QF1", 1), breaker(2, "QF1", 2), // same class, other bays
			{ID: 3, Class: ClassGenerator, Name: "QF1", Ports: []Port{{Name: "1"}}}, // other class, in no function
		},
	}
	if rep := CheckNames(d, NameOptions{}); len(rep.Conflicts) != 0 {
		t.Fatalf("per function: %+v", rep.Conflicts)
	}
	rep := CheckNames(d, NameOptions{Global: true})
	if len(rep.Conflicts) != 1 || rep.Conflicts[0].Scope != NameScopeGlobal || rep.Conflicts[0].Class != string(ClassBreaker) || len(rep.Conflicts[0].Items) != 2 {
		t.Fatalf("global: %+v", rep.Conflicts)
	}
}

func TestCheckNamesUnnamedFunctions(t *testing.T) {
	d := &Diagram{
		Functions: []Function{
			{ID: 1, Kind: FunctionVoltageLevel, Code: "E", Number: 1},
			{ID: 2, Parent: 1, Kind: FunctionOther, Code: "H", Number: 1},
			{ID: 3, Kind: FunctionVoltageLevel, Code: "E", Number: 2},
			{ID: 4, Parent: 3, Kind: FunctionOther, Code: "H", Number: 1, Name: "Set"},
		},
		Elements: []Element{{ID: 10, Class: ClassLoad, Name: "L1", Function: 2}, {ID: 11, Class: ClassLoad, Name: "L2", Function: 4}},
	}
	var got []int
	for _, it := range CheckNames(d, NameOptions{}).Unnamed {
		if it.Kind == "function" {
			got = append(got, it.ID)
		}
	}
	if len(got) != 3 || got[0] != 1 || got[1] != 2 || got[2] != 3 {
		t.Errorf("unnamed functions with elements = %v, want [1 2 3] (level 3 holds a named connection)", got)
	}
}
