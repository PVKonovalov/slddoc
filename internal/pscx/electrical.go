package pscx

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/PVKonovalov/slddoc/internal/model"
	"github.com/PVKonovalov/slddoc/internal/windingorder"
)

const manualData = "master:Line_ManualYZ"

// reader takes the numbers of one source parameter set into fields, noting what it took and what it couldn't.
type reader struct {
	b      *builder
	item   *ReportItem
	role   string
	defn   string
	params Params
}

func (b *builder) read(item *ReportItem, role string, u *User) reader {
	return reader{b: b, item: item, role: role, defn: u.Defn, params: u.Params}
}

// num returns the parameter in unit. A value that is no plain number stays raw and is logged.
func (r reader) num(name, unit string) (float64, bool) {
	s := r.params.Get(name)
	q, err := ParseQuantity(s)
	if err == nil {
		var v float64
		if v, err = q.In(unit); err == nil {
			return v, true
		}
	}
	r.item.Empty = append(r.item.Empty, name)
	r.b.report.warn("%s %s: %s %q is not a usable number; kept as written only", r.item.Kind, r.item.Name, name, s)
	return 0, false
}

// set records that param went into field with value, and returns a pointer to it.
func (r reader) set(param, field string, value float64) *float64 {
	if value == 0 {
		value = 0 // no negative zero
	}
	r.item.mapped(r.role, r.defn, param, field, value, false)
	return &value
}

func (r reader) derived(param, field string, value float64) *float64 {
	r.item.mapped(r.role, r.defn, param, field, value, true)
	return &value
}

// assume marks the last mapping as resting on an unconfirmed meaning.
func (r reader) assume(format string, args ...any) {
	if n := len(r.item.Mapped); n > 0 {
		r.item.Mapped[n-1].Assumption = true
	}
	r.b.report.info("assumption: "+format, args...)
}

func (r reader) empty(field, format string, args ...any) {
	r.item.Empty = append(r.item.Empty, field)
	r.b.report.warn(format, args...)
}

// direct reads param in unit, times factor, into field; nil when it has no usable number.
func (r reader) direct(param, unit, field string, factor float64) *float64 {
	v, ok := r.num(param, unit)
	if !ok {
		return nil
	}
	return r.set(param, field, v*factor)
}

// transformer reads a transformer's windings, then puts them in CIM's end order, the highest rated voltage first
// (PSCAD's winding 1 may be the generator side): each winding keeps its drawing slot and its port moves with it.
func (b *builder) transformer(e *model.Element, comp *Component, item *ReportItem) {
	b.transformerWindings(e, comp, item)
	probe := model.Diagram{VoltageClasses: b.d.VoltageClasses, Elements: []model.Element{*e}}
	if windingorder.Reorder(&probe, nil) == 0 {
		return
	}
	*e = probe.Elements[0]
	swap := func(field string) string {
		switch {
		case strings.HasPrefix(field, "windings[0]"):
			return "windings[1]" + field[len("windings[0]"):]
		case strings.HasPrefix(field, "windings[1]"):
			return "windings[0]" + field[len("windings[1]"):]
		}
		return field
	}
	for i := range item.Mapped {
		item.Mapped[i].Field = swap(item.Mapped[i].Field)
	}
	for i := range item.Empty {
		item.Empty[i] = swap(item.Empty[i])
	}
	b.report.info("transformer %s: winding 2 has the higher rated voltage, so it is end 1 (CIM orders ends from the highest voltage)", item.Name)
}

func (b *builder) transformerWindings(e *model.Element, comp *Component, item *ReportItem) {
	r := b.read(item, "item", comp.User)
	nets := []int{comp.Port("W1").Net, comp.Port("W2").Net}
	e.Windings = []model.TransformerWinding{{Voltage: b.voltage(nets[0])}, {Voltage: b.voltage(nets[1])}}
	w1, w2 := &e.Windings[0], &e.Windings[1]
	s, okS := r.num("Tmva", "MVA")
	if okS {
		w1.RatedS, w2.RatedS = r.set("Tmva", "windings[0].ratedS", s), r.set("Tmva", "windings[1].ratedS", s)
	}
	w1.RatedU = r.direct("V1", "kV", "windings[0].ratedU", 1)
	w2.RatedU = r.direct("V2", "kV", "windings[1].ratedU", 1)

	if okS && w1.RatedU != nil && s > 0 {
		zb := *w1.RatedU * *w1.RatedU / s
		ideal := r.params.Get("Ideal") == "1"
		if xl, ok := r.num("Xl", "pu"); ok {
			w1.X = r.set("Xl", "windings[0].x", xl*zb)
		}
		if cul, ok := r.num("CuL", "pu"); ok {
			w1.R = r.set("CuL", "windings[0].r", cul*zb)
		}
		switch {
		case ideal:
			w1.G, w1.B = r.set("Ideal", "windings[0].g", 0), r.set("Ideal", "windings[0].b", 0)
		default:
			nll, okN := r.num("NLL", "pu")
			im, okI := r.num("Im1", "pu")
			if okN {
				w1.G = r.set("NLL", "windings[0].g", nll/zb)
			}
			if okN && okI {
				// CIM's PowerTransformerEnd.b sign: negative for the magnetizing branch.
				w1.B = r.set("Im1", "windings[0].b", -math.Sqrt(max(0, im*im-nll*nll))/zb)
			}
		}
	}

	grounded := b.t.Nets[comp.Port("N").Net-1].Grounded
	yd := [2]string{r.params.Get("YD1"), r.params.Get("YD2")}
	for i, w := range []*model.TransformerWinding{w1, w2} {
		name := "YD" + strconv.Itoa(i+1)
		field := "windings[" + strconv.Itoa(i) + "].scheme"
		switch {
		case yd[i] == "1":
			w.Scheme = model.SchemeDelta
		case yd[i] == "0" && grounded:
			w.Scheme, w.Grounding = model.SchemeWyeN, model.GroundingSolid
		case yd[i] == "0":
			w.Scheme = model.SchemeWye
		default:
			r.empty(field, "transformer %s: winding connection %q is unknown", item.Name, yd[i])
			continue
		}
		item.mapped("item", comp.User.Defn, name, field, string(w.Scheme), false)
	}
	if yd[0] == yd[1] {
		clock := 0
		w2.PhaseAngleClock = &clock
		item.mapped("item", comp.User.Defn, "YD2", "windings[1].phaseAngleClock", 0, false)
	} else {
		r.empty("windings[1].phaseAngleClock", "assumption: the codes of Lead are unknown, so a Y-D clock number is left empty")
	}

	tapped := map[string]int{"1": 0, "2": 1}
	i, ok := tapped[r.params.Get("Tap")]
	if !ok {
		return
	}
	w := &e.Windings[i]
	w.TapChanger = true
	item.mapped("item", comp.User.Defn, "Tap", "windings["+strconv.Itoa(i)+"].tapChanger", true, false)
	for _, tap := range b.t.Taps {
		if tap.Transformer != comp {
			continue
		}
		role := "attached-unconnected"
		if tap.Connected {
			role = "attached"
		}
		b.attached[tap.Const] = true
		addSet(e.SourceParams, role, tap.Const.User.Defn, tap.Const.User.Params)
		if tap.Connected {
			c := b.read(item, role, tap.Const.User)
			w.TapRatio = c.direct("Value", "pu", "windings["+strconv.Itoa(i)+"].tapRatio", 1)
			c.assume("a const on a transformer's tap input is its per-unit ratio")
		}
	}
}

// impedance stores a source's r + jx from a magnitude (Ω) and angle (degrees).
func polar(z, deg float64) (float64, float64) {
	return z * math.Cos(deg*math.Pi/180), z * math.Sin(deg*math.Pi/180)
}

func (b *builder) source(e *model.Element, comp *Component, item *ReportItem) {
	r := b.read(item, "item", comp.User)
	el := &model.Electrical{}
	e.Electrical = el
	first := comp.User.Defn == sourceP
	power, base, mode := "Sbase", "Vbase", "Spec"
	if first {
		power, base, mode = "MVA", "Vm", "Term"
	}
	el.RatedS = r.direct(power, "MVA", "ratedS", 1)
	el.RatedU = r.direct(base, "kV", "ratedU", 1)

	terminal := r.params.Get(mode) == "1"
	if terminal {
		el.SourceMode = model.SourceAtTerminal
	} else {
		el.SourceMode = model.SourceBehindImpedance
	}
	item.mapped("item", comp.User.Defn, mode, "sourceMode", el.SourceMode, false)
	r.assume("%s=1 means the source is specified at its terminal", mode)

	switch {
	case first:
		if es, ok := r.num("Es", "kV"); ok && el.RatedU != nil && *el.RatedU > 0 {
			el.USet = r.set("Es", "uSet", es / *el.RatedU)
		}
		el.UAngle = r.direct("Ph", "deg", "uAngle", 1)
	case terminal:
		el.USet = r.direct("Vpu", "pu", "uSet", 1)
		el.UAngle = r.direct("PhT", "deg", "uAngle", 1)
	default:
		if vm, ok := r.num("Vm", "kV"); ok && el.RatedU != nil && *el.RatedU > 0 {
			el.USet = r.set("Vm", "uSet", vm / *el.RatedU)
			r.assume("Vm/Vbase is the voltage behind the impedance")
		}
		el.UAngle = r.direct("Ph", "deg", "uAngle", 1)
	}
	// electrical.p and .q are positive when drawn from the network; PSCAD's are positive when generated.
	if s := el.RatedS; s != nil {
		el.P = r.direct("Pinit", "pu", "p", -*s)
		el.Q = r.direct("Qinit", "pu", "q", -*s)
	}
	if first {
		el.TargetU = r.direct("Vdes", "pu", "targetU", 1)
		r.assume("Vdes is the voltage setpoint")
		b.impedanceModel1(r, el)
	} else {
		b.impedanceModel2(r, el)
	}
}

func (b *builder) impedanceModel1(r reader, el *model.Electrical) {
	if r.params.Get("Imp") != "1" {
		r.empty("r", "source %s: Imp=%s: how the source impedance type combines R and L is unknown; impedance left empty",
			r.item.Name, r.params.Get("Imp"))
		return
	}
	z, ok := r.num("Z1", "ohm")
	phi, okPhi := r.num("Phi1", "deg")
	if !ok || !okPhi {
		return
	}
	x1, y1 := polar(z, phi)
	el.R = r.set("Z1", "r", x1)
	r.assume("Imp=1 means the impedance is entered as Z1 at angle Phi1")
	el.X = r.set("Phi1", "x", y1)
	if r.params.Get("Type") == "4" {
		r.b.report.info("assumption: source3 Type=4 may be R-R//L, which polar data does not define uniquely; Z1 at Phi1 is taken as the impedance at the fundamental frequency")
	}
	if r.params.Get("ZSeq") == "0" {
		el.R0, el.X0 = r.set("ZSeq", "r0", x1), r.set("ZSeq", "x0", y1)
		r.assume("ZSeq=0 means the zero-sequence impedance equals the positive-sequence one")
		return
	}
	z0, ok0 := r.num("Z0", "ohm")
	phi0, okPhi0 := r.num("Phi0", "deg")
	if ok0 && okPhi0 {
		a, c := polar(z0, phi0)
		el.R0, el.X0 = r.set("Z0", "r0", a), r.set("Phi0", "x0", c)
	}
}

func (b *builder) impedanceModel2(r reader, el *model.Electrical) {
	if typ := r.params.Get("Type"); typ != "2" {
		r.empty("r", "source %s: impedance type %s is not confirmed; impedance left empty", r.item.Name, typ)
		return
	}
	if v, ok := r.num("R", "ohm"); ok {
		el.R = r.set("R", "r", v)
		el.X = r.set("Type", "x", 0)
		r.assume("source_3 Type=2 is a resistive source")
	}
}

func (b *builder) load(e *model.Element, comp *Component, item *ReportItem) {
	r := b.read(item, "item", comp.User)
	el := &model.Electrical{}
	e.Electrical = el
	el.P = r.direct("PO", "MW", "p", 3)
	el.Q = r.direct("QO", "MVAR", "q", 3)
	el.NomU = r.direct("VBO", "kV", "nomU", math.Sqrt(3))
	el.PExponent = r.direct("NP", "pu", "pExponent", 1)
	el.QExponent = r.direct("NQ", "pu", "qExponent", 1)
}

func (b *builder) capacitor(e *model.Element, comp *Component, net int, item *ReportItem) {
	r := b.read(item, "item", comp.User)
	el := &model.Electrical{}
	e.Electrical = el
	if kv := b.netKV[net]; kv > 0 {
		el.NomU = &kv
	}
	c, ok := r.num("C", "uF")
	if !ok {
		return
	}
	if b.freq == 0 {
		r.empty("bPerSection", "capacitor %s: no frequency to turn C into a susceptance", item.Name)
		return
	}
	susceptance := 2 * math.Pi * b.freq * c * 1e-6
	one := 1
	el.MaximumSections, el.NormalSections = &one, &one
	el.BPerSection = r.set("C", "bPerSection", susceptance)
	for _, p := range comp.Ports {
		if p.Open || b.t.Nets[p.Net-1].Grounded {
			el.B0PerSection = r.set("C", "b0PerSection", susceptance)
			break
		}
	}
}

// lineBase is the rated voltage of the line's active data set, as written; "" for a coupled PI.
func lineBase(l *Line) string {
	u := rowUser(l, manualData)
	if l.Coupled || u == nil {
		return ""
	}
	if u.Params.Get("PU") == "3" {
		return u.Params.Get("VR2")
	}
	return u.Params.Get("VR")
}

func rowUser(l *Line, defn string) *User {
	if l.Row == nil || l.Row.Canvas == nil {
		return nil
	}
	for _, u := range l.Row.Canvas.Users {
		if u.Defn == defn {
			return u
		}
	}
	return nil
}

func (b *builder) lineData(c *model.Connector, l *Line, item *ReportItem) {
	sp := c.SourceParams
	if l.Module != nil {
		addSet(sp, "module", l.Module.Defn, l.Module.Params)
		if def := b.c.Definition(strings.TrimPrefix(l.Module.Defn, b.c.Name+":")); def != nil && def.Canvas != nil {
			for _, u := range def.Canvas.Users {
				if u != l.Wrapper {
					addSet(sp, "module", u.Defn, u.Params)
				}
			}
		}
	}
	addSet(sp, "wrapper", l.Wrapper.Defn, l.Wrapper.Params)
	if l.Row != nil {
		role := "row"
		if l.Coupled {
			role = "definition"
		}
		addDefinition(sp, role, l.Row)
	}
	item.mapped("wrapper", l.Wrapper.Defn, "Name", "name", l.Name, false)
	el := &model.Electrical{}
	c.Electrical = el
	if l.Coupled {
		b.coupledPI(el, l, item)
		return
	}
	w := b.read(item, "wrapper", l.Wrapper)
	km, ok := w.num("Length", "km")
	if !ok {
		return
	}
	el.Length = w.set("Length", "length", km)
	u := rowUser(l, manualData)
	if u == nil {
		w.empty("r", "line %s: no manual data entry; electrical values left empty", l.Name)
		return
	}
	freq := b.freq
	if f, ok := w.num("Freq", "Hz"); ok {
		freq = f
	}
	b.manualLine(el, b.read(item, "row", u), km*1000, 2*math.Pi*freq)
}

// sequence reads one sequence's series r, x and shunt b of a whole line from the data set PU selects.
func sequence(row reader, method string, zero bool, length, omega, zb float64, fields [3]string) (r, x, bch *float64) {
	pick := func(positive, z string) string {
		if zero {
			return z
		}
		return positive
	}
	switch method {
	case "0", "1":
		rn, xn, cn := pick("RPUP", "RPUZ"), pick("XLPUP", "XLPUZ"), pick("XCPUP", "XCPUZ")
		ru, xu, cu, factor := "pu/m", "pu/m", "pu*m", zb
		if method == "1" {
			rn, xn, cn = pick("RP", "RZ"), pick("XLP", "XLZ"), pick("XCP", "XCZ")
			ru, xu, cu, factor = "ohm/m", "ohm/m", "ohm*m", 1
		}
		if v, ok := row.num(rn, ru); ok {
			r = row.set(rn, fields[0], v*factor*length)
		}
		if v, ok := row.num(xn, xu); ok {
			x = row.set(xn, fields[1], v*factor*length)
		}
		if v, ok := row.num(cn, cu); ok && v != 0 {
			bch = row.set(cn, fields[2], length/(v*factor))
		}
	case "2":
		rn, tn, zn := pick("RTP", "RTZ"), pick("TTP", "TTZ"), pick("ZTP", "ZTZ")
		if v, ok := row.num(rn, "ohm/m"); ok {
			r = row.set(rn, fields[0], v*length)
		}
		travel, okT := row.num(tn, "s/m")
		surge, okZ := row.num(zn, "ohm")
		if okT && okZ && surge != 0 {
			x = row.set(zn, fields[1], omega*surge*travel*length)
			bch = row.set(tn, fields[2], omega*travel*length/surge)
		}
	case "3":
		rn, xn, bn := pick("RPUP2", "RPUZ2"), pick("XLPUP2", "XLPUZ2"), pick("BPUP2", "BPUZ2")
		if v, ok := row.num(rn, "pu/m"); ok {
			r = row.set(rn, fields[0], v*zb*length)
		}
		if v, ok := row.num(xn, "pu/m"); ok {
			x = row.set(xn, fields[1], v*zb*length)
		}
		if v, ok := row.num(bn, "pu/m"); ok {
			bch = row.set(bn, fields[2], v/zb*length)
		}
	}
	return r, x, bch
}

func (b *builder) manualLine(el *model.Electrical, row reader, length, omega float64) {
	method := row.params.Get("PU")
	name := row.item.Name
	if method < "0" || method > "3" || len(method) != 1 {
		row.empty("r", "line %s: data entry method PU=%s is not implemented; electrical values left empty", name, method)
		return
	}
	var zb float64
	if method == "0" || method == "3" {
		v, s := "VR", "MVA"
		if method == "3" {
			v, s = "VR2", "MVA2"
		}
		kv, okV := row.num(v, "kV")
		mva, okS := row.num(s, "MVA")
		if !okV || !okS || mva == 0 {
			return
		}
		zb = kv * kv / mva
	}
	if method != "3" {
		row.b.report.info("assumption: line data entry methods 0-2 use VR and MVA as their base")
	}
	el.R, el.X, el.Bch = sequence(row, method, false, length, omega, zb, [3]string{"r", "x", "bch"})
	zero := [3]string{"r0", "x0", "b0ch"}
	switch row.params.Get("Estim") {
	case "0":
		el.R0, el.X0, el.B0ch = sequence(row, method, true, length, omega, zb, zero)
	case "1":
		rest, okR := row.num("REst", "pu")
		zest, okZ := row.num("ZEst", "pu")
		test, okT := row.num("TEst", "pu")
		if okR && el.R != nil {
			el.R0 = row.derived("REst", "r0", rest**el.R)
		}
		if okZ && okT && el.X != nil {
			el.X0 = row.derived("ZEst", "x0", zest*test**el.X)
		}
		if okZ && okT && zest != 0 && el.Bch != nil {
			el.B0ch = row.derived("TEst", "b0ch", *el.Bch*test/zest)
		}
	case "2":
		if el.R != nil && el.X != nil && el.Bch != nil {
			r0, x0, b0 := *el.R, *el.X, *el.Bch
			el.R0, el.X0, el.B0ch = row.derived("Estim", "r0", r0), row.derived("Estim", "x0", x0), row.derived("Estim", "b0ch", b0)
		}
	default:
		row.empty("r0", "line %s: unknown zero-sequence representation Estim=%s", name, row.params.Get("Estim"))
	}
}

var scriptValue = regexp.MustCompile(`(?m)^\s*REAL\s+(LS|R2|C)_(\d\d)\s*=\s*([0-9.Ee+-]+)\s*\*\s*len\s*$`)

// coupledPI derives a coupled PI section's sequence values from its definition's script.
func (b *builder) coupledPI(el *model.Electrical, l *Line, item *ReportItem) {
	w := b.read(item, "wrapper", l.Wrapper)
	length, ok := w.num("len", "m")
	if !ok {
		return
	}
	el.Length = w.set("len", "length", length/1000)
	values := map[string]float64{}
	for _, s := range l.Row.Scripts {
		for _, m := range scriptValue.FindAllStringSubmatch(strings.ReplaceAll(s.Text, "\r", ""), -1) {
			if v, err := strconv.ParseFloat(m[3], 64); err == nil {
				values[m[1]+m[2]] = v * length
			}
		}
	}
	for _, name := range []string{"LS11", "LS12", "R211", "R212", "C11", "C12"} {
		if _, ok := values[name]; !ok {
			w.empty("r", "line %s: the coupled PI script has another form; electrical values left empty", l.Name)
			return
		}
	}
	if b.freq == 0 {
		w.empty("x", "line %s: no frequency for the coupled PI section", l.Name)
		return
	}
	omega := 2 * math.Pi * b.freq
	script := reader{b: b, item: item, role: "definition", defn: l.Row.Name}
	ls, lm, rs, rm, cg, cm := values["LS11"], values["LS12"], values["R211"], values["R212"], values["C11"], values["C12"]
	el.R = script.derived("R2_11", "r", rs-rm)
	el.X = script.derived("LS_11", "x", omega*(ls-lm))
	el.R0 = script.derived("R2_12", "r0", rs+2*rm)
	el.X0 = script.derived("LS_12", "x0", omega*(ls+2*lm))
	el.Bch = script.derived("C_11", "bch", 2*omega*(cg+3*cm)*1e-6)
	el.B0ch = script.derived("C_12", "b0ch", 2*omega*cg*1e-6)
	b.report.info("assumption: line %s: the susceptances of a coupled PI section are derived from its capacitance matrix", l.Name)
}
