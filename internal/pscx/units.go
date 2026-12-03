package pscx

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Quantity is a parameter value split into its number and unit ("" when the file gives none).
type Quantity struct {
	Value float64
	Unit  string
}

// units gives each known unit its dimension and its factor to the dimension's base unit.
var units = map[string]struct {
	dim    string
	factor float64
}{
	"V": {"voltage", 1}, "kV": {"voltage", 1e3},
	"VA": {"power", 1}, "MVA": {"power", 1e6},
	"W": {"active", 1}, "MW": {"active", 1e6},
	"VAR": {"reactive", 1}, "MVAR": {"reactive", 1e6},
	"F": {"capacitance", 1}, "mF": {"capacitance", 1e-3}, "uF": {"capacitance", 1e-6},
	"H":   {"inductance", 1},
	"ohm": {"resistance", 1}, "Mohm*m": {"resistance-length", 1e6}, "ohm*m": {"resistance-length", 1},
	"ohm/m": {"resistance/length", 1}, "S/m": {"conductance/length", 1}, "mho/m": {"conductance/length", 1},
	"pu": {"pu", 1}, "pu/m": {"pu/length", 1}, "pu*m": {"pu-length", 1}, "%": {"pu", 0.01},
	"m": {"length", 1}, "km": {"length", 1e3},
	"s": {"time", 1}, "ms": {"time", 1e-3}, "s/m": {"time/length", 1},
	"Hz": {"frequency", 1}, "deg": {"angle", 1}, "kA": {"current", 1e3}, "A": {"current", 1},
}

// ParseQuantity splits a value such as "100.0 [MVA]". An expression, a variable, a non-finite number or an unknown unit
// is an error.
func ParseQuantity(s string) (Quantity, error) {
	text := strings.TrimSpace(s)
	var unit string
	if i := strings.IndexByte(text, '['); i >= 0 {
		rest, ok := strings.CutSuffix(text[i+1:], "]")
		if !ok {
			return Quantity{}, fmt.Errorf("pscx: not a number with a unit: %q", s)
		}
		unit, text = strings.TrimSpace(rest), strings.TrimSpace(text[:i])
		if _, ok := units[unit]; !ok {
			return Quantity{}, fmt.Errorf("pscx: unknown unit in %q", s)
		}
	}
	v, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return Quantity{}, fmt.Errorf("pscx: not a number: %q", s)
	}
	return Quantity{Value: v, Unit: unit}, nil
}

// In returns the quantity in the unit to; a quantity without a unit is taken to be in it already.
func (q Quantity) In(to string) (float64, error) {
	if q.Unit == "" || q.Unit == to {
		return q.Value, nil
	}
	from, target := units[q.Unit], units[to]
	if from.dim == "" || from.dim != target.dim {
		return 0, fmt.Errorf("pscx: cannot convert %q to %q", q.Unit, to)
	}
	return q.Value * from.factor / target.factor, nil
}
