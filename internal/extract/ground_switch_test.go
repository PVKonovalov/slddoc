package extract

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/PVKonovalov/slddoc/internal/model"
	"github.com/PVKonovalov/slddoc/internal/render"
)

// The fixtures are xsde2svg 1.4.37 (one group) and 1.4.38 (two groups) output of the same synthetic ground switches:
// for each variant (normal, ShortDraw, ЗОН-10_7), size steps -2 to 5, four turns, closed then open with xMirror (which
// xsde2svg does not draw). Those without a turn have no transform. A third reading drops data-scale, as markup of
// xsde2svg before 1.4.28 has none.
func TestExtract_GroundSwitchXsde2svgForms(t *testing.T) {
	const count = 3 * 8 * 4 * 2
	type original struct {
		anchor, port  model.Point
		orient, scale int
	}
	want := func(i int) original {
		variant, step, turn, open := i/64, i/8%8-2, i/2%4, i%2
		o := original{anchor: model.Point{X: float64(500 * (1 + turn*2 + open)), Y: float64(500 * (1 + variant*8 + step + 2))},
			orient: []int{0, 90, 180, 270}[turn], scale: step}
		lead := math.Trunc([]float64{12, 12, 14}[variant] * math.Pow(math.Sqrt2, float64(step)))
		o.port = model.Rotate(model.Point{X: o.anchor.X, Y: o.anchor.Y + lead}, o.anchor, float64(o.orient))
		return o
	}
	scaleAttr := regexp.MustCompile(` data-scale="-?\d+"`)
	read := func(name, openState string, noScaleAttr bool) *model.Diagram {
		raw, err := os.ReadFile("testdata/ground_switch_xsde2svg_" + name + ".svg")
		if err != nil {
			t.Fatal(err)
		}
		var wires strings.Builder
		for i := range count {
			o := want(i)
			dx, dy := o.port.X-o.anchor.X, o.port.Y-o.anchor.Y
			n := math.Hypot(dx, dy)
			q := model.Point{X: o.port.X + 100*dx/n, Y: o.port.Y + 100*dy/n}
			fmt.Fprintf(&wires, "<polyline points=\"%g,%g %g,%g\" style=\"fill:none;stroke:coral;stroke-width:1\" data-voltage=\"coral\" data-type=\"22\" id=\"%d\" />\n",
				o.port.X, o.port.Y, q.X, q.Y, 1000+i)
		}
		svg := strings.Replace(string(raw), "</svg>", wires.String()+"</svg>", 1)
		svg = strings.ReplaceAll(svg, `data-state="0"`, `data-state="`+openState+`"`)
		if noScaleAttr {
			svg = scaleAttr.ReplaceAllString(svg, "")
		}
		d, report, err := Extract([]byte(svg), "", nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(report.Failed) != 0 || len(d.Elements) != count || len(d.Connectors) != count {
			t.Fatalf("%s: failed %v, elements = %d, connectors = %d", name, report.Failed, len(d.Elements), len(d.Connectors))
		}
		return d
	}

	for _, openState := range []string{"0", "2"} {
		for _, noScaleAttr := range []bool{false, true} {
			for _, name := range []string{"old", "new"} {
				d := read(name, openState, noScaleAttr)
				for _, e := range d.Elements {
					i := e.ID - 1
					o, state := want(i), []string{"1", openState}[i%2]
					if e.Class != model.ClassGroundSwitch || e.Shape != "54" || e.Name != fmt.Sprintf("GS %d", e.ID) ||
						e.State == nil || fmt.Sprint(*e.State) != state || e.X != o.anchor.X || e.Y != o.anchor.Y ||
						(e.Orient+360)%360 != o.orient || e.Mirror || e.Scale != o.scale {
						t.Fatalf("%s, no data-scale %v: element %+v (state %v), want %+v state %s", name, noScaleAttr, e, e.State, o, state)
					}
					wired := false
					for _, c := range d.Connectors {
						if c.ID == 1000+i {
							// The wire starts at the free end, so the port is there when they share a node.
							wired = c.From == e.Ports[0].Node && math.Hypot(c.Points[0].X-o.port.X, c.Points[0].Y-o.port.Y) < 1e-6
						}
					}
					if !wired {
						t.Fatalf("%s: element %d is not on its wire at %v", name, e.ID, o.port)
					}
				}
			}
			if before, after := read("old", openState, noScaleAttr), read("new", openState, noScaleAttr); !reflect.DeepEqual(before, after) {
				t.Fatalf("open state %s: the two forms import differently", openState)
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
	terminals := map[int]model.Point{}
	for _, c := range d.Connectors {
		terminals[c.ID-999] = c.Points[0]
	}
	for _, template := range []string{groundSwitchOneGroup, groundSwitchTwoGroups} {
		lib := render.NewSymbolLibrary(map[string]string{"54": groundSwitchTwoGroups})
		source := render.NewSymbolLibrary(map[string]string{"54": template})
		drawn := d
		for round := range 3 {
			var buf bytes.Buffer
			if err := render.Render(drawn, source, &buf, render.Static, "", nil); err != nil {
				t.Fatal(err)
			}
			got, report, err := Extract(buf.Bytes(), "", nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(report.Failed) != 0 || len(got.Elements) != len(d.Elements) {
				t.Fatalf("round %d: elements = %d, failed %v", round, len(got.Elements), report.Failed)
			}
			for _, e := range got.Elements {
				o := d.Elements[e.ID-1]
				near := func(a, b model.Point) bool { return math.Hypot(a.X-b.X, a.Y-b.Y) < 1e-3 }
				if !near(model.Point{X: e.X, Y: e.Y}, model.Point{X: o.X, Y: o.Y}) || (e.Orient+360)%360 != o.Orient ||
					e.Mirror != o.Mirror || e.Scale != o.Scale || !reflect.DeepEqual(e.State, o.State) {
					t.Fatalf("round %d: element %+v, want %+v", round, e, o)
				}
				wired := false
				for _, c := range got.Connectors {
					if c.From == e.Ports[0].Node || c.To == e.Ports[0].Node {
						wired = near(c.Points[0], terminals[e.ID]) || near(c.Points[len(c.Points)-1], terminals[e.ID])
					}
				}
				if !wired {
					t.Fatalf("round %d: element %d is not on its wire", round, e.ID)
				}
			}
			drawn, source = got, lib
		}
	}
}
