package render

import (
	"bytes"
	"strings"
	"testing"

	"github.com/PVKonovalov/slddoc/internal/model"
)

func converterDiagram(sides model.ConverterSides) *model.Diagram {
	return &model.Diagram{
		Width: 400, Height: 400,
		VoltageClasses: []model.VoltageClass{{ID: 1, Name: "400kV", Color: "#ff0000"}, {ID: 2, Name: "220kV", Color: "#0000ff"}},
		Nodes:          []model.Node{{ID: 1}, {ID: 2}},
		Elements: []model.Element{{
			ID: 7, Class: model.ClassAcDcConverter, Shape: "330005", X: 100, Y: 100, Sides: sides,
			Ports: []model.Port{{Name: "1", Node: 1}, {Name: "2", Node: 2}},
		}},
		Connectors: []model.Connector{{ID: 8, Kind: model.KindBusWork, Voltage: 1, From: 1, To: 9}, {ID: 9, Kind: model.KindBusWork, Voltage: 2, From: 2, To: 10}},
	}
}

func renderConverter(t *testing.T, d *model.Diagram, mode RenderMode) string {
	t.Helper()
	var buf bytes.Buffer
	if err := Render(d, NewSymbolLibrary(map[string]string{"330005": ""}), &buf, mode, "", nil); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestRender_ConverterHalvesAndSides(t *testing.T) {
	cases := []struct {
		sides      model.ConverterSides
		half1      string
		half2      string
		wantGlyphs []string
	}{
		{"", `data-terminal="1" data-voltage="#ff0000"`, `data-terminal="2" data-voltage="#0000ff"`, []string{">~<", ">~<"}},
		{model.SidesAcAc, `data-terminal="1" data-voltage="#ff0000"`, `data-terminal="2" data-voltage="#0000ff"`, []string{">~<", ">~<"}},
		{model.SidesDcAc, `data-terminal="1" data-voltage="#ff0000"`, `data-terminal="2" data-voltage="#0000ff"`, []string{">=<", ">~<"}},
		{model.SidesAcDc, `data-terminal="1" data-voltage="#ff0000"`, `data-terminal="2" data-voltage="#0000ff"`, []string{">~<", ">=<"}},
		{"DC/DC", `data-terminal="1" data-voltage="#ff0000"`, `data-terminal="2" data-voltage="#0000ff"`, []string{">~<", ">~<"}},
	}
	for _, c := range cases {
		out := renderConverter(t, converterDiagram(c.sides), Interactive)
		for _, want := range append([]string{c.half1, c.half2}, c.wantGlyphs...) {
			if !strings.Contains(out, want) {
				t.Errorf("sides %q: missing %q in\n%s", c.sides, want, out)
			}
		}
		if strings.Contains(out, `<rect`) || strings.Contains(out, "h 7 M") {
			t.Errorf("sides %q: a middle \"=\" is drawn", c.sides)
		}
		outer := out[strings.Index(out, `<g id="7"`):]
		outer = outer[:strings.Index(outer, ">")]
		if strings.Contains(outer, "data-voltage") {
			t.Errorf("sides %q: outer group carries data-voltage: %s", c.sides, outer)
		}
	}
}

func TestRender_ConverterUnconnectedIsNeutral(t *testing.T) {
	d := converterDiagram("")
	d.Connectors = nil
	out := renderConverter(t, d, Static)
	if strings.Contains(out, "data-voltage") {
		t.Errorf("an unconnected converter carries data-voltage:\n%s", out)
	}
	if !strings.Contains(out, `data-terminal="1"`) || !strings.Contains(out, `data-terminal="2"`) {
		t.Errorf("halves lost their data-terminal:\n%s", out)
	}
}

func TestRender_ConverterTransformerWindingVoltage(t *testing.T) {
	d := converterDiagram("")
	d.Connectors = nil
	d.Elements = append(d.Elements, model.Element{
		ID: 20, Class: model.ClassPowerTransformer, Shape: "47",
		Ports:    []model.Port{{Name: "1", Node: 5}, {Name: "2", Node: 1}},
		Windings: []model.TransformerWinding{{Voltage: 2}, {Voltage: 1}},
	})
	if out := renderConverter(t, d, Interactive); !strings.Contains(out, `data-terminal="1" data-voltage="#ff0000"`) {
		t.Errorf("terminal 1 did not take the winding's voltage:\n%s", out)
	}
}

func TestRender_ConverterLiesHorizontal(t *testing.T) {
	out := renderConverter(t, converterDiagram(""), Interactive)
	if !strings.Contains(out, "M -20 0 L -14 0") || !strings.Contains(out, "M 20 0 L 14 0") {
		t.Errorf("terminal 1 is not the left lead and terminal 2 the right one:\n%s", out)
	}
}

// A mirrored or turned converter keeps its glyphs upright: in a Static render the glyph's own placement composes with
// the element's to a plain translation.
func TestRender_ConverterGlyphsStayUpright(t *testing.T) {
	for _, orient := range []int{0, 90, 180, -90} {
		for _, mirror := range []bool{false, true} {
			d := converterDiagram("")
			d.Elements[0].Orient, d.Elements[0].Mirror = orient, mirror
			out := renderConverter(t, d, Static)
			if !strings.Contains(out, ">~<") || strings.Contains(out, "NaN") {
				t.Errorf("orient %d mirror %v:\n%s", orient, mirror, out)
			}
		}
	}
}

// The voltage class kept in Windings[n] wins over what the terminal meets.
func TestRender_ConverterOwnVoltageClasses(t *testing.T) {
	d := converterDiagram("")
	d.Elements[0].Windings = []model.TransformerWinding{{Voltage: 2}, {Voltage: 1}}
	out := renderConverter(t, d, Interactive)
	if !strings.Contains(out, `data-terminal="1" data-voltage="#0000ff"`) || !strings.Contains(out, `data-terminal="2" data-voltage="#ff0000"`) {
		t.Errorf("own classes not used:\n%s", out)
	}
}

// A size step scales the whole drawing, strokes excepted, as it does for every template symbol.
func TestRender_ConverterSizeStep(t *testing.T) {
	d := converterDiagram("")
	d.Elements[0].Scale = 2
	out := renderConverter(t, d, Interactive)
	if !strings.Contains(out, "scale(2)") || !strings.Contains(out, "stroke-width:0.5") {
		t.Errorf("size step not applied:\n%s", out)
	}
}
