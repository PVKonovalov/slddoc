package render

import (
	"fmt"
	"io"
	"math"

	"github.com/PVKonovalov/slddoc/internal/model"
)

// converterNeutral is the colour of what belongs to no terminal and of a half that is DC or meets no voltage.
const converterNeutral = "gray"

// ConverterTerminalVoltages gives each AC/DC converter of d (by element id) the VoltageClass of its terminals 1 and 2:
// the one set in Windings[0] and Windings[1], else what the terminal meets: the first wire on the terminal's node that carries one, otherwise the first other element on it (a
// transformer by its winding at that port). 0 means none.
func ConverterTerminalVoltages(d *model.Diagram) map[int][2]int {
	out := map[int][2]int{}
	for _, e := range d.Elements {
		if e.Class != model.ClassAcDcConverter {
			continue
		}
		var v [2]int
		for i := range min(len(e.Windings), 2) {
			v[i] = e.Windings[i].Voltage
		}
		for _, p := range e.Ports {
			n := 0
			switch p.Name {
			case "1":
				n = 0
			case "2":
				n = 1
			default:
				continue
			}
			if v[n] == 0 {
				v[n] = voltageAtNode(d, p.Node, e.ID)
			}
		}
		out[e.ID] = v
	}
	return out
}

func voltageAtNode(d *model.Diagram, node, self int) int {
	for _, c := range d.Connectors {
		if (c.From == node || c.To == node) && c.Voltage != 0 {
			return c.Voltage
		}
	}
	for i := range d.Elements {
		o := &d.Elements[i]
		if o.ID == self || o.Class == model.ClassAcDcConverter {
			continue
		}
		for _, p := range o.Ports {
			if p.Node != node {
				continue
			}
			if o.Class == model.ClassPowerTransformer {
				var k int
				if _, err := fmt.Sscan(p.Name, &k); err == nil && k >= 1 && k <= len(o.Windings) && o.Windings[k-1].Voltage != 0 {
					return o.Windings[k-1].Voltage
				}
				continue
			}
			if o.Voltage != 0 {
				return o.Voltage
			}
		}
	}
	return 0
}

// withConverterVoltages returns e with its TerminalVoltages set from voltages when it is a converter.
func withConverterVoltages(e model.Element, voltages map[int][2]int) model.Element {
	if e.Class == model.ClassAcDcConverter {
		e.TerminalVoltages = voltages[e.ID]
	}
	return e
}

// writeAcDcConverter draws an AC/DC converter (shape 330005): a 28 x 28 square on its horizontal axis (terminal 1 left, terminal 2
// right) cut by its diagonal from bottom left to top right, each terminal's half (its two square edges, its "~" or "=" and its lead) a group of its own with
// data-terminal and, for an AC half meeting a voltage, data-voltage; the diagonal and the middle "=" (drawn only when
// both sides are AC) are neutral and carry neither. The outer group has no data-voltage.
func writeAcDcConverter(w io.Writer, e model.Element, voltageColor map[int]string, background string, mode RenderMode) {
	attrs := ` data-type="330005"`
	if mode == Interactive {
		attrs += ` data-editor-kind="element"`
	}
	fmt.Fprintf(w, "<g id=\"%d\" data-name=\"%s\"%s transform=\"translate(%s,%s) rotate(%d)%s\">\n",
		e.ID, esc(e.Name), attrs, model.FmtNum(e.X), model.FmtNum(e.Y), e.Orient, mirrorScale(e.Mirror))

	// Written for terminals above and below, then swapped (pt): the converter lies on its horizontal axis, terminal 1
	// on the left and terminal 2 on the right; Orient turns it.
	pt := func(x, y float64) string {
		x, y = y, x
		return model.FmtNum(x) + " " + model.FmtNum(y)
	}
	const h, lead, span = 14.0, 6.0, 20.0
	edges := [2]string{
		fmt.Sprintf("M %s L %s L %s", pt(h, -h), pt(-h, -h), pt(-h, h)),
		fmt.Sprintf("M %s L %s L %s", pt(-h, h), pt(h, h), pt(h, -h)),
	}
	leads := [2]string{
		fmt.Sprintf("M %s L %s", pt(0, -span), pt(0, -h)),
		fmt.Sprintf("M %s L %s", pt(0, span), pt(0, h)),
	}
	marks := [2][2]float64{{-7, -7}, {7, 7}}
	for i := range 2 {
		dc := model.ConverterSideDC(&e, i+1)
		color, voltage := converterNeutral, ""
		if !dc {
			if c := voltageColor[e.TerminalVoltages[i]]; c != "" {
				color, voltage = c, fmt.Sprintf(" data-voltage=\"%s\"", esc(c))
			}
		}
		fmt.Fprintf(w, "<g data-terminal=\"%d\"%s>\n", i+1, voltage)
		fmt.Fprintf(w, "<path d=\"%s\" stroke-linecap=\"square\" style=\"fill:none;stroke:%s;stroke-width:1\" />\n", edges[i], esc(color))
		fmt.Fprintf(w, "<path d=\"%s\" style=\"fill:none;stroke:%s;stroke-width:1\" />\n", leads[i], esc(color))
		mx, my := marks[i][0], marks[i][1]
		mx, my = my, mx
		glyph := "~"
		if dc {
			glyph = "="
		}
		writeUprightText(w, e, mx, my, glyph, color)
		fmt.Fprint(w, "</g>\n")
	}

	fmt.Fprintf(w, "<path d=\"M %s L %s\" style=\"fill:none;stroke:%s;stroke-width:1\" />\n", pt(h, -h), pt(-h, h), converterNeutral)
	if !model.ConverterSideDC(&e, 1) && !model.ConverterSideDC(&e, 2) {
		fmt.Fprintf(w, "<rect x=\"-4.5\" y=\"-3.5\" width=\"9\" height=\"7\" style=\"fill:%s;stroke:none\" />\n", esc(background))
		fmt.Fprintf(w, "<path d=\"M -3.5 -1.5 h 7 M -3.5 1.5 h 7\" style=\"fill:none;stroke:%s;stroke-width:1\" />\n", converterNeutral)
	}
	fmt.Fprint(w, "</g>\n")
}

// writeUprightText writes a one-glyph text centred on (x, y) that stays upright whatever e's Orient and Mirror.
func writeUprightText(w io.Writer, e model.Element, x, y float64, glyph, color string) {
	text := fmt.Sprintf("<text x=\"%s\" y=\"%s\" style=\"fill:%s;font-size:12px;font-family:Arial;text-anchor:middle;dominant-baseline:middle\">%s</text>\n",
		model.FmtNum(x), model.FmtNum(y), esc(color), glyph)
	switch {
	case e.Mirror:
		// translate(x,y) scale(-1,1) rotate(-Orient) translate(-x,-y) as one matrix, so that a Static render can
		// carry it over to absolute coordinates.
		rad := float64(e.Orient) * math.Pi / 180
		cos, sin := math.Round(math.Cos(rad)), math.Round(math.Sin(rad))
		a, b, c, d := -cos, -sin, -sin, cos
		fmt.Fprintf(w, "<g transform=\"matrix(%s %s %s %s %s %s)\">\n%s</g>\n",
			model.FmtNum(a), model.FmtNum(b), model.FmtNum(c), model.FmtNum(d),
			model.FmtNum(x-(a*x+c*y)), model.FmtNum(y-(b*x+d*y)), text)
	case e.Orient != 0:
		fmt.Fprintf(w, "<g transform=\"rotate(%d,%s,%s)\">\n%s</g>\n", -e.Orient, model.FmtNum(x), model.FmtNum(y), text)
	default:
		io.WriteString(w, text)
	}
}
