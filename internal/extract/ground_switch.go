package extract

import (
	"math"

	"github.com/PVKonovalov/slddoc/internal/model"
	"github.com/PVKonovalov/slddoc/internal/render"
	"github.com/PVKonovalov/slddoc/internal/svgtree"
)

// groundSwitchForm is one way shape 54 is drawn at one size step: the lengths that tell it apart from the others, and
// lead, the distance from the anchor to the lead's free end. closed and open are the blade's length and the offset of
// its middle from the lead's axis, used where two forms measure alike.
type groundSwitchForm struct {
	step                        int
	tail, gap, contact, ground  float64
	lead                        float64
	closed, open, openOffCentre float64
}

// groundSwitchForms are the library template (drawn at step 0 and sized by its transform) and xsde2svg's three
// element_54.go variants (normal, ShortDraw, ЗОН-10_7), which truncate every length to an integer at their size step.
var groundSwitchForms = func() []groundSwitchForm {
	forms := []groundSwitchForm{{tail: 7, gap: 20, contact: 8, ground: 16, lead: 10}}
	for step := render.MinSizeStep; step <= render.MaxSizeStep; step++ {
		s := func(v int) float64 { return math.Trunc(float64(v) * math.Pow(math.Sqrt2, float64(step))) }
		forms = append(forms,
			groundSwitchForm{step: step, tail: s(9), gap: s(20), contact: 2 * s(4), ground: 4 * s(4), lead: s(12),
				closed: 2 * s(5), open: 3 * s(4), openOffCentre: 2*s(3) - 1.5*s(4)},
			groundSwitchForm{step: step, tail: s(7), gap: s(15), contact: 2 * s(3), ground: 4 * s(4), lead: s(12),
				closed: 2 * s(5), open: 2 * s(5)},
			groundSwitchForm{step: step, tail: s(18), gap: s(40), contact: 2 * s(8), ground: 4 * s(6), lead: s(14)})
	}
	return forms
}()

// groundSwitchDrawing returns the form the paths of a ground switch are drawn in: its lead, the two contacts, the
// widest bar of the ground mark, and the blade where those alone fit two forms. ok is false for a drawing of no
// known form.
func groundSwitchDrawing(paths []*svgtree.RawNode) (form groundSwitchForm, ok bool) {
	var lines, blade [][]model.Point
	for _, p := range paths {
		subpaths, err := model.ParseSubpaths(p.Attr("d"))
		if err != nil {
			return form, false
		}
		if _, isBlade := p.Attrs["data-state"]; isBlade {
			blade = subpaths
		} else {
			lines = append(lines, subpaths...)
		}
	}
	if len(lines) < 4 {
		return form, false
	}
	for _, l := range lines[:3] {
		if len(l) < 2 {
			return form, false
		}
	}
	lead, near, far := lines[0], lines[1], lines[2]
	ground := 0.0
	for _, l := range lines[3:] {
		if len(l) > 1 {
			ground = max(ground, math.Abs(l[1].X-l[0].X))
		}
	}
	same := func(a, b float64) bool { return math.Abs(a-b) < 1e-6 }
	var found []groundSwitchForm
	for _, f := range groundSwitchForms {
		if same(lead[0].Y-lead[1].Y, f.tail) && same(math.Abs(near[0].Y-far[0].Y), f.gap) &&
			same(math.Abs(near[1].X-near[0].X), f.contact) && same(ground, f.ground) {
			found = append(found, f)
		}
	}
	if len(found) == 1 {
		return found[0], true
	}
	if len(blade) == 0 || len(blade[0]) < 2 {
		return form, false
	}
	a, b := blade[0][0], blade[0][1]
	for _, f := range found {
		if same(a.X, b.X) && same(math.Abs(b.Y-a.Y), f.closed) ||
			same(a.Y, b.Y) && same(math.Abs(b.X-a.X), f.open) && same((a.X+b.X)/2-lead[0].X, f.openOffCentre) {
			return f, true
		}
	}
	return form, false
}

// transformMirrored reports whether transform flips its element horizontally, as this editor writes a Mirror.
func transformMirrored(transform string) bool {
	ops, err := render.ParseTransformList(transform)
	if err != nil {
		return false
	}
	for _, op := range ops {
		if op.Name == "scale" && len(op.Args) == 2 && op.Args[0] == -1 && op.Args[1] == 1 {
			return true
		}
	}
	return false
}
