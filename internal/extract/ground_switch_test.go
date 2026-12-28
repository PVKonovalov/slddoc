package extract

import (
	"bytes"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/PVKonovalov/slddoc/internal/model"
	"github.com/PVKonovalov/slddoc/internal/render"
)

// The fixtures are xsde2svg 1.4.37 (one group) and 1.4.38 (two groups) output of the same synthetic ground switches:
// for each variant (normal, ShortDraw, ЗОН-10_7), four orientations, closed then open. The one without a turn has no
// transform.
func TestExtract_GroundSwitchXsde2svgForms(t *testing.T) {
	read := func(name, openState string) *model.Diagram {
		raw, err := os.ReadFile("testdata/ground_switch_xsde2svg_" + name + ".svg")
		if err != nil {
			t.Fatal(err)
		}
		var wires strings.Builder
		for i := range 24 {
			variant, turn, closed := i/8, i/2%4, i%2
			anchor := model.Point{X: float64(100 * (1 + turn*2 + closed)), Y: float64(100 + 150*variant)}
			lead := []float64{12, 12, 14}[variant]
			angle := float64([]int{0, 90, 180, -90}[turn])
			p := model.Rotate(model.Point{X: anchor.X, Y: anchor.Y + lead}, anchor, angle)
			q := model.Rotate(model.Point{X: anchor.X, Y: anchor.Y + lead + 20}, anchor, angle)
			fmt.Fprintf(&wires, "<polyline points=\"%g,%g %g,%g\" style=\"fill:none;stroke:coral;stroke-width:1\" data-voltage=\"coral\" data-type=\"22\" id=\"%d\" />\n",
				p.X, p.Y, q.X, q.Y, 1000+i)
		}
		svg := strings.Replace(string(raw), "</svg>", wires.String()+"</svg>", 1)
		svg = strings.ReplaceAll(svg, `data-state="0"`, `data-state="`+openState+`"`)
		d, report, err := Extract([]byte(svg), "", nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(report.Failed) != 0 {
			t.Fatalf("%s: failed %v", name, report.Failed)
		}
		return d
	}

	for _, openState := range []string{"0", "2"} {
		before, after := read("old", openState), read("new", openState)
		if !reflect.DeepEqual(before, after) {
			t.Fatalf("open state %s: the two forms import differently:\n%+v\n%+v", openState, before, after)
		}
		if len(after.Elements) != 24 || len(after.Connectors) != 24 {
			t.Fatalf("elements = %d, connectors = %d, want 24 each", len(after.Elements), len(after.Connectors))
		}
		for _, e := range after.Elements {
			i := e.ID - 1
			state := []string{"1", openState}[i%2]
			if e.Class != model.ClassGroundSwitch || e.Shape != "54" || e.Name != fmt.Sprintf("GS %d", e.ID) ||
				e.State == nil || fmt.Sprint(*e.State) != state || e.Orient != []int{0, 90, 180, -90}[i/2%4] {
				t.Errorf("element %+v, want ground switch in state %s", e, state)
			}
			connected := false
			for _, c := range after.Connectors {
				connected = connected || c.ID == 1000+i && (c.From == e.Ports[0].Node || c.To == e.Ports[0].Node)
			}
			if !connected {
				t.Errorf("element %d is not on its wire", e.ID)
			}
		}
	}
}

// The library templates of shape 54 before and after its drawing was split in two halves.
const (
	groundSwitchOneGroup = `<path d="M 0 10 v -7 m -4 0 h 8 m -8 -20 h 8 m -4 0 v -8 m -8 0 h 16 m -3 -3 h -10 m 3 -3 h 4" style="fill:none;stroke:{color};stroke-width:1" />
<path d="{state:M 0 -2 v -10|M 6 -7 h -12|M -4.6 -11.6 l 9.2 9.2}"{stateAttr} style="fill:none;stroke:{color};stroke-width:1" />`
	groundSwitchTwoGroups = `<g data-terminal="1" data-voltage="{color}">
<path d="M 0 10 v -7 m -4 0 h 8" style="fill:none;stroke:{color};stroke-width:1" />
</g>
<g data-terminal="2">
<path d="M -4 -17 h 8 m -4 0 v -8 m -8 0 h 16 m -3 -3 h -10 m 3 -3 h 4" style="fill:none;stroke:gray;stroke-width:1" />
<path d="{state:M 0 -2 v -10|M 6 -7 h -12|M -4.6 -11.6 l 9.2 9.2}"{stateAttr} style="fill:none;stroke:gray;stroke-width:1" />
</g>`
)

func TestExtract_GroundSwitchLibraryForms(t *testing.T) {
	d := &model.Diagram{Width: 2000, Height: 2000, VoltageClasses: []model.VoltageClass{{ID: 1, Name: "110kV", Color: "#00a0f0"}}}
	i := 0
	for _, state := range []*int{nil, new(0), new(1), new(2)} {
		for _, orient := range []int{0, 90, 180, 270} {
			for _, mirror := range []bool{false, true} {
				for _, scale := range []int{-1, 0, 2} {
					anchor := model.Point{X: float64(100 + i%12*100), Y: float64(100 + i/12*100)}
					lead := 10 * model.SizeFactor(scale)
					p := model.Rotate(model.Point{X: anchor.X, Y: anchor.Y + lead}, anchor, float64(orient))
					q := model.Rotate(model.Point{X: anchor.X, Y: anchor.Y + lead + 20}, anchor, float64(orient))
					d.Nodes = append(d.Nodes, model.Node{ID: 2000 + i}, model.Node{ID: 3000 + i})
					d.Elements = append(d.Elements, model.Element{ID: 1 + i, Class: model.ClassGroundSwitch, Shape: "54",
						Name: fmt.Sprintf("GS %d", i), X: anchor.X, Y: anchor.Y, Orient: orient, Mirror: mirror, Scale: scale,
						State: state, Voltage: 1, Ports: []model.Port{{Name: "1", Node: 2000 + i}}})
					d.Connectors = append(d.Connectors, model.Connector{ID: 1000 + i, Kind: model.KindOverheadLine, Voltage: 1,
						From: 2000 + i, To: 3000 + i, Points: []model.Point{p, q}})
					i++
				}
			}
		}
	}
	for _, mode := range []render.RenderMode{render.Static, render.Interactive} {
		read := func(template string) *model.Diagram {
			var buf bytes.Buffer
			lib := render.NewSymbolLibrary(map[string]string{"54": template})
			if err := render.Render(d, lib, &buf, mode, "", nil); err != nil {
				t.Fatal(err)
			}
			got, report, err := Extract(buf.Bytes(), "", nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(report.Failed) != 0 || len(got.Elements) != len(d.Elements) {
				t.Fatalf("mode %v: elements = %d, failed %v", mode, len(got.Elements), report.Failed)
			}
			return got
		}
		before, after := read(groundSwitchOneGroup), read(groundSwitchTwoGroups)
		if !reflect.DeepEqual(before, after) {
			t.Errorf("mode %v: the two forms import differently", mode)
			for n := range before.Elements {
				if !reflect.DeepEqual(before.Elements[n], after.Elements[n]) {
					t.Fatalf("first: %+v\n%+v", before.Elements[n], after.Elements[n])
				}
			}
		}
	}
}
