package model

import (
	"math"
	"strconv"
	"strings"
)

// SourceParams is the complete parameter data an item was imported from, kept verbatim so that nothing is lost where
// the model has no field for it. It never affects rendering or topology.
type SourceParams struct {
	// Source names the tool the data came from, "pscad".
	Source string     `xml:"source,attr" json:"source"`
	Sets   []ParamSet `xml:"set" json:"sets"`
}

// ParamSet is the parameters of one source component. Role says what it is to the item: "item", "wrapper", "row",
// "attached", ...
type ParamSet struct {
	Role   string        `xml:"role,attr" json:"role"`
	Defn   string        `xml:"defn,attr,omitempty" json:"defn,omitempty"`
	Params []SourceParam `xml:"param" json:"params,omitempty"`
	Texts  []SourceText  `xml:"text" json:"texts,omitempty"`
}

// SourceParam is one parameter. Unit holds the unit of a plain number ("100.0" and "MVA"); a value that is no plain
// number (an expression, a variable, text) stays whole in Value, written as in the source, with no Unit.
type SourceParam struct {
	Name  string `xml:"name,attr" json:"name"`
	Value string `xml:"value,attr" json:"value"`
	Unit  string `xml:"unit,attr,omitempty" json:"unit,omitempty"`
}

// SplitUnit splits a source value written as "<number> [<unit>]" into the number and the unit. Any other value is
// returned whole with an empty unit.
func SplitUnit(s string) (value, unit string) {
	text := strings.TrimSpace(s)
	i := strings.IndexByte(text, '[')
	if i <= 0 {
		return s, ""
	}
	unit, ok := strings.CutSuffix(text[i+1:], "]")
	number := strings.TrimSpace(text[:i])
	if f, err := strconv.ParseFloat(number, 64); !ok || err != nil || math.IsNaN(f) || math.IsInf(f, 0) || strings.TrimSpace(unit) == "" {
		return s, ""
	}
	return number, strings.TrimSpace(unit)
}

// SourceText is a named block of source text, such as a component's script.
type SourceText struct {
	Name string `xml:"name,attr" json:"name"`
	Text string `xml:",chardata" json:"text"`
}
