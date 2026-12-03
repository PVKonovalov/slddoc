package pscx

import (
	"math"
	"strings"
	"testing"

	"github.com/PVKonovalov/slddoc/internal/model"
)

// The tests here pin what docs/PSCX_FORMAT.md §7 (in sld-editor) lists as assumed and no sample shows.

func params(pairs ...string) Params {
	var out Params
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, Param{Name: pairs[i], Value: pairs[i+1]})
	}
	return out
}

func logged(r Report, part string) bool {
	for _, e := range r.Log {
		if strings.Contains(e.Text, part) {
			return true
		}
	}
	return false
}

// Assumption 1: line data entry methods 0–2.
func TestLineMethods(t *testing.T) {
	const length, omega = 1000.0, 314.0
	zb := 110.0 * 110.0 / 100
	for method, tc := range map[string]struct {
		params    Params
		r, x, bch float64
	}{
		"0": {params("VR", "110 [kV]", "MVA", "100 [MVA]", "RPUP", "1e-6 [pu/m]", "XLPUP", "4e-6 [pu/m]", "XCPUP", "5e5 [pu*m]"),
			1e-6 * zb * length, 4e-6 * zb * length, length / (5e5 * zb)},
		"1": {params("RP", "1e-4 [ohm/m]", "XLP", "4e-4 [ohm/m]", "XCP", "300 [Mohm*m]"),
			1e-4 * length, 4e-4 * length, length / 300e6},
		"2": {params("RTP", "1e-4 [ohm/m]", "TTP", "3.4e-9 [s/m]", "ZTP", "400 [ohm]"),
			1e-4 * length, omega * 400 * 3.4e-9 * length, omega * 3.4e-9 * length / 400},
	} {
		b := &builder{}
		el := &model.Electrical{}
		row := append(params("PU", method, "Estim", "2"), tc.params...)
		b.manualLine(el, reader{b: b, item: &ReportItem{}, role: "row", params: row}, length, omega)
		if el.R == nil || el.X == nil || el.Bch == nil || !near(*el.R, tc.r) || !near(*el.X, tc.x) || !near(*el.Bch, tc.bch) {
			t.Errorf("PU=%s: %s, want r %v x %v bch %v", method, show(el), tc.r, tc.x, tc.bch)
		}
		if !logged(b.report, "methods 0-2") {
			t.Errorf("PU=%s: the assumption is not logged", method)
		}
	}
}

// Assumption 3: a Y-Δ transformer's clock number is left empty.
func TestDeltaClockEmpty(t *testing.T) {
	b := &builder{t: &Topology{Nets: []Net{{ID: 1}, {ID: 2}, {ID: 3, Grounded: true}}}, d: &model.Diagram{}, voltages: map[float64]int{}}
	comp := &Component{User: &User{Defn: "master:xfmr-3p2w", Params: params("YD1", "0", "YD2", "1", "Tap", "0")},
		Ports: []Connection{{Name: "W1", Net: 1}, {Name: "W2", Net: 2}, {Name: "N", Net: 3}}}
	e := &model.Element{SourceParams: &model.SourceParams{}}
	b.transformer(e, comp, &ReportItem{})
	w := e.Windings
	if w[1].PhaseAngleClock != nil || w[0].Scheme != model.SchemeWyeN || w[1].Scheme != model.SchemeDelta || !logged(b.report, "Lead") {
		t.Errorf("windings %+v, log %v", w, b.report.Log)
	}
}

func sourceOf(t *testing.T, defn string, p Params) (*model.Electrical, Report) {
	t.Helper()
	b := &builder{d: &model.Diagram{}}
	e := &model.Element{}
	b.source(e, &Component{User: &User{Defn: defn, Params: p}}, &ReportItem{})
	return e.Electrical, b.report
}

// Assumption 5: source3's Term, Imp, ZSeq and Vdes.
func TestSourceModel1Codes(t *testing.T) {
	base := []string{"MVA", "100 [MVA]", "Vm", "110 [kV]", "Es", "115.5 [kV]", "Ph", "5 [deg]", "Z1", "10 [ohm]",
		"Phi1", "80 [deg]", "ZSeq", "0", "Vdes", "1.02 [pu]", "Type", "4"}
	el, report := sourceOf(t, sourceP, params(append(base, "Term", "0", "Imp", "1")...))
	if el.SourceMode != model.SourceBehindImpedance || !near(*el.USet, 1.05) || !near(*el.TargetU, 1.02) ||
		!near(*el.R, 10*math.Cos(80*math.Pi/180)) || *el.R0 != *el.R || *el.X0 != *el.X || !logged(report, "R-R//L") {
		t.Errorf("polar: %s", show(el))
	}
	el, report = sourceOf(t, sourceP, params(append(base, "Term", "1", "Imp", "0")...))
	if el.SourceMode != model.SourceAtTerminal || el.R != nil || el.X != nil || el.R0 != nil || !logged(report, "left empty") {
		t.Errorf("lumped: %s", show(el))
	}
}

// Assumption 6: source_3's Spec and Type, and Vm/Vbase behind the impedance.
func TestSourceModel2Codes(t *testing.T) {
	base := []string{"Sbase", "100 [MVA]", "Vbase", "100 [kV]", "Vm", "105 [kV]", "Ph", "3 [deg]", "R", "2 [ohm]", "Spec", "0"}
	el, report := sourceOf(t, sourceP2, params(append(base, "Type", "2")...))
	if el.SourceMode != model.SourceBehindImpedance || !near(*el.USet, 1.05) || *el.R != 2 || *el.X != 0 || !logged(report, "Vm/Vbase") {
		t.Errorf("resistive: %s", show(el))
	}
	for _, typ := range []string{"1", "3", "4", "5", "6"} {
		el, report := sourceOf(t, sourceP2, params(append(base, "Type", typ)...))
		if el.R != nil || el.X != nil || el.Ideal || !logged(report, "not confirmed") {
			t.Errorf("type %s: %s", typ, show(el))
		}
	}
}
