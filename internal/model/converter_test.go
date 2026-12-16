package model

import "testing"

func TestNormalizeConverterSides(t *testing.T) {
	d := &Diagram{Elements: []Element{
		{ID: 1, Class: ClassAcDcConverter, Sides: "DC/DC"},
		{ID: 2, Class: ClassAcDcConverter, Sides: SidesDcAc},
		{ID: 3, Class: ClassAcDcConverter},
	}}
	warnings := NormalizeConverterSides(d)
	if len(warnings) != 1 || d.Elements[0].Sides != "" || d.Elements[1].Sides != SidesDcAc {
		t.Errorf("warnings %v, sides %q %q", warnings, d.Elements[0].Sides, d.Elements[1].Sides)
	}
	if again := NormalizeConverterSides(d); len(again) != 0 {
		t.Errorf("a normalized diagram warns again: %v", again)
	}
}
