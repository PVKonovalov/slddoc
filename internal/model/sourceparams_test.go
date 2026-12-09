package model

import (
	"bytes"
	"reflect"
	"testing"
)

func TestSourceParamsAndSourceFieldsRoundTrip(t *testing.T) {
	v := 60.0
	ratio, uset := 1.025, 1.0475000000000001
	params := &SourceParams{Source: "pscad", Sets: []ParamSet{
		{Role: "item", Defn: "master:x", Params: []SourceParam{{Name: "R", Value: ".6861e-7", Unit: "pu/m"}, {Name: "Empty", Value: ""}}},
		{Role: "definition", Texts: []SourceText{{Name: "Computations", Text: "REAL  A = 1*len\r\nREAL <B> & \"C\"\n "}}},
	}}
	d := &Diagram{
		Width: 100, Height: 100, Frequency: &v, SourceParams: params,
		Elements: []Element{{ID: 1, Class: ClassGenerator, Shape: "173", SourceParams: params,
			Electrical: &Electrical{SourceMode: SourceAtTerminal, USet: &uset, Ideal: true}},
			{ID: 2, Class: ClassPowerTransformer, Shape: "47", Windings: []TransformerWinding{{TapRatio: &ratio}, {}}}},
		Connectors: []Connector{{ID: 3, Kind: KindOverheadLine, SourceParams: params}},
		Labels:     []Label{{ID: 4, Text: "note\ntwo", SourceParams: params}, {ID: 5, Text: "plain"}},
	}
	var buf bytes.Buffer
	if err := d.Save(&buf); err != nil {
		t.Fatal(err)
	}
	got, err := Load(&buf)
	if err != nil {
		t.Fatal(err)
	}
	for name, p := range map[string]*SourceParams{"diagram": got.SourceParams, "element": got.Elements[0].SourceParams,
		"connector": got.Connectors[0].SourceParams, "label": got.Labels[0].SourceParams} {
		if !reflect.DeepEqual(p, params) {
			t.Errorf("%s: %+v", name, p)
		}
	}
	if got.Labels[0].Text != "note\ntwo" || got.Labels[1].Text != "plain" {
		t.Errorf("label texts %q %q", got.Labels[0].Text, got.Labels[1].Text)
	}
	if !reflect.DeepEqual(got.Elements[0].Electrical, d.Elements[0].Electrical) ||
		*got.Elements[1].Windings[0].TapRatio != ratio || *got.Frequency != v {
		t.Errorf("fields lost: %+v", got.Elements)
	}
}

func TestSplitUnit(t *testing.T) {
	for in, want := range map[string][2]string{
		"100.0 [MVA]": {"100.0", "MVA"},
		"1e-6 [pu/m]": {"1e-6", "pu/m"},
		"5 [%]":       {"5", "%"},
		"50":          {"50", ""},
		"":            {"", ""},
		"2*x [km]":    {"2*x [km]", ""},
		"Bus [1]":     {"Bus [1]", ""},
		"[kV]":        {"[kV]", ""},
		"10 []":       {"10 []", ""},
		"10 [kV":      {"10 [kV", ""},
		"NaN [kV]":    {"NaN [kV]", ""},
	} {
		if v, u := SplitUnit(in); v != want[0] || u != want[1] {
			t.Errorf("SplitUnit(%q) = %q, %q; want %q, %q", in, v, u, want[0], want[1])
		}
	}
}
