package model

import (
	"cmp"
	"maps"
	"slices"
	"strings"
	"unicode"
)

// lookalikes maps the Cyrillic letters that look like a Latin one to it. Diagrams of Russian origin mix the two
// alphabets, and "В-10" and "B-10" look the same to a dispatcher. Capitals: А В Е К М Н О Р С Т Х У І; small: а е о р с
// у х і (the other small letters differ in shape from their Latin counterparts).
var lookalikes = map[rune]rune{
	'А': 'A', 'В': 'B', 'Е': 'E', 'К': 'K', 'М': 'M', 'Н': 'H', 'О': 'O', 'Р': 'P', 'С': 'C', 'Т': 'T', 'Х': 'X', 'У': 'Y', 'І': 'I',
	'а': 'a', 'е': 'e', 'о': 'o', 'р': 'p', 'с': 'c', 'у': 'y', 'х': 'x', 'і': 'i',
}

// LookalikeTable returns the Cyrillic → Latin letter pairs NameKey and ToLatin treat as the same letter.
func LookalikeTable() map[rune]rune { return maps.Clone(lookalikes) }

var cyrillicOf = func() map[rune]rune {
	out := make(map[rune]rune, len(lookalikes))
	for c, l := range lookalikes {
		out[l] = c
	}
	return out
}()

func isCyrillic(r rune) bool { return unicode.Is(unicode.Cyrillic, r) }
func isLatin(r rune) bool    { return unicode.Is(unicode.Latin, r) }

// NameKey is what two names are compared by: surrounding spaces trimmed, inner runs of whitespace one space, every
// Cyrillic lookalike (LookalikeTable) its Latin letter, and case folded. Two names conflict when their keys are equal.
func NameKey(name string) string {
	var b strings.Builder
	for _, r := range strings.Join(strings.Fields(name), " ") {
		if l, ok := lookalikes[r]; ok {
			r = l
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// ToLatin returns name with every Cyrillic lookalike replaced by its Latin letter; ok is false when a Cyrillic letter
// is left (one without a lookalike), so the name can't be written in Latin letters alone.
func ToLatin(name string) (string, bool) {
	ok := true
	out := strings.Map(func(r rune) rune {
		if l, found := lookalikes[r]; found {
			return l
		}
		if isCyrillic(r) {
			ok = false
		}
		return r
	}, name)
	return out, ok
}

// ToCyrillic returns name with every Latin letter that has a Cyrillic lookalike replaced by it; ok is false when a
// Latin letter is left.
func ToCyrillic(name string) (string, bool) {
	ok := true
	out := strings.Map(func(r rune) rune {
		if c, found := cyrillicOf[r]; found {
			return c
		}
		if isLatin(r) {
			ok = false
		}
		return r
	}, name)
	return out, ok
}

// MixesAlphabets reports whether name has both Latin and Cyrillic letters.
func MixesAlphabets(name string) bool {
	latin, cyrillic := false, false
	for _, r := range name {
		latin = latin || isLatin(r)
		cyrillic = cyrillic || isCyrillic(r)
	}
	return latin && cyrillic
}

// NameItem is an item taking part in the name check: its kind ("element", "connector", or "function" for an unnamed
// bay, busbar system or voltage level), id and index in that slice of the diagram, class (an element's class, a
// connector's or function's kind) and name as written. Designation is a function's full designation.
type NameItem struct {
	Kind        string `json:"kind"`
	ID          int    `json:"id"`
	Index       int    `json:"index"`
	Class       string `json:"class,omitempty"`
	Name        string `json:"name,omitempty"`
	Designation string `json:"designation,omitempty"`
}

// The scopes a name must be unique in (NameConflict.Scope).
const (
	// NameScopeFunction is the items of one function: a bay, or a voltage level for items directly in one.
	NameScopeFunction = "function"
	// NameScopeDiagram is the equipment in no function, or all of it in a diagram without functions.
	NameScopeDiagram = "diagram"
	// NameScopeLines is the overhead and cable lines of the whole diagram: a line belongs to no bay.
	NameScopeLines = "lines"
	// NameScopeGlobal is the elements of one class in the whole diagram, whatever their function (NameOptions.Global).
	NameScopeGlobal = "global"
)

// NameOptions tunes CheckNames. Skip is the shape codes whose elements are not checked. Global compares the names of
// the elements of one class across the whole diagram, instead of inside one function.
type NameOptions struct {
	Skip   []string
	Global bool
}

// NameConflict is a set of items of one scope whose names have the same NameKey.
type NameConflict struct {
	Scope string `json:"scope"`
	// Function is the function (bay or level) of the scope, for NameScopeFunction; Designation is its full designation.
	Function    int    `json:"function,omitempty"`
	Designation string `json:"designation,omitempty"`
	// Class is the element class compared, for NameScopeGlobal.
	Class string     `json:"class,omitempty"`
	Key   string     `json:"key"`
	Items []NameItem `json:"items"`
}

// MixedName is an item whose name mixes Latin and Cyrillic letters. Latin and Cyrillic are the name written in one
// alphabet, empty when that is not possible (a letter without a lookalike is left).
type MixedName struct {
	Item     NameItem `json:"item"`
	Latin    string   `json:"latin,omitempty"`
	Cyrillic string   `json:"cyrillic,omitempty"`
}

// NameMismatch is a designated element (its name starts with "=") whose name does not start with the designation of the
// connection it belongs to, e.g. "=E1=H03-QA1" in connection =E1=H05 (it was moved with its name kept). Expected is the
// designation of its connection.
type NameMismatch struct {
	Item     NameItem `json:"item"`
	Expected string   `json:"expected"`
}

// NameReport is what CheckNames found.
type NameReport struct {
	// Conflicts are names that are not unique in their scope, by scope, then name.
	Conflicts []NameConflict `json:"conflicts"`
	// Unnamed are the items with an empty name, in diagram order, then the functions with elements and no name.
	Unnamed []NameItem `json:"unnamed"`
	// Mixed are the items whose name mixes the two alphabets, with or without a duplicate.
	Mixed []MixedName `json:"mixed"`
	// Mismatched are the designated elements whose name doesn't match their connection (DesignationMatches).
	Mismatched []NameMismatch `json:"mismatched"`
}

// DesignationMatches reports whether name, a designation such as "=E1=H03-QA1", belongs to the function whose full
// designation is designation ("=E1=H03"): it starts with it and a "-". A name that is not a designation (it doesn't
// start with "=") always matches.
func DesignationMatches(name, designation string) bool {
	return !strings.HasPrefix(name, "=") || strings.HasPrefix(name, designation+"-")
}

// CheckNames checks that the name of every equipment item (an element with terminals or windings) is unique among the
// items of its own function, or among those in no function (all of them in a diagram without functions), and that the
// names of overhead and cable lines are unique among the lines; BusWork wires and the elements whose shape is in skip don't take part. Names are compared by
// NameKey; an empty name is listed as Unnamed and never as a duplicate; a name mixing Latin and Cyrillic letters is
// listed in Mixed whether or not it has a duplicate; a designated element whose name doesn't start with its
// connection's designation is listed in Mismatched.
func CheckNames(d *Diagram, opt NameOptions) NameReport {
	rep := NameReport{Conflicts: []NameConflict{}, Unnamed: []NameItem{}, Mixed: []MixedName{}, Mismatched: []NameMismatch{}}
	type scope struct {
		scope    string
		function int
		class    Class
	}
	groups := map[scope]map[string][]NameItem{}
	var order []scope
	known := map[int]bool{}
	for _, f := range d.Functions {
		known[f.ID] = true
	}
	add := func(sc scope, it NameItem) {
		if strings.TrimSpace(it.Name) == "" {
			rep.Unnamed = append(rep.Unnamed, it)
			return
		}
		if MixesAlphabets(it.Name) {
			m := MixedName{Item: it}
			if l, ok := ToLatin(it.Name); ok {
				m.Latin = l
			}
			if c, ok := ToCyrillic(it.Name); ok {
				m.Cyrillic = c
			}
			rep.Mixed = append(rep.Mixed, m)
		}
		if groups[sc] == nil {
			groups[sc] = map[string][]NameItem{}
			order = append(order, sc)
		}
		k := NameKey(it.Name)
		groups[sc][k] = append(groups[sc][k], it)
	}
	for i, e := range d.Elements {
		if !CarriesMRID(e) || slices.Contains(opt.Skip, e.Shape) {
			continue
		}
		sc := scope{NameScopeDiagram, 0, ""}
		if e.Function != 0 && known[e.Function] {
			sc = scope{NameScopeFunction, e.Function, ""}
		}
		it := NameItem{Kind: "element", ID: e.ID, Index: i, Class: string(e.Class), Name: e.Name}
		if opt.Global {
			sc = scope{NameScopeGlobal, 0, e.Class}
		}
		if e.Function != 0 && known[e.Function] {
			if want := FunctionDesignation(d.Functions, e.Function); !DesignationMatches(e.Name, want) {
				rep.Mismatched = append(rep.Mismatched, NameMismatch{Item: it, Expected: want})
			}
		}
		add(sc, it)
	}
	for i, c := range d.Connectors {
		if c.Kind == KindOverheadLine || c.Kind == KindCableLine {
			add(scope{NameScopeLines, 0, ""}, NameItem{Kind: "connector", ID: c.ID, Index: i, Class: string(c.Kind), Name: c.Name})
		}
	}
	for _, sc := range order {
		for key, items := range groups[sc] {
			if len(items) < 2 {
				continue
			}
			slices.SortFunc(items, func(a, b NameItem) int { return cmp.Compare(a.ID, b.ID) })
			c := NameConflict{Scope: sc.scope, Function: sc.function, Class: string(sc.class), Key: key, Items: items}
			if sc.function != 0 {
				c.Designation = FunctionDesignation(d.Functions, sc.function)
			}
			rep.Conflicts = append(rep.Conflicts, c)
		}
	}
	rank := map[string]int{NameScopeFunction: 0, NameScopeGlobal: 1, NameScopeDiagram: 2, NameScopeLines: 3}
	slices.SortFunc(rep.Conflicts, func(a, b NameConflict) int {
		return cmp.Or(cmp.Compare(rank[a.Scope], rank[b.Scope]), cmp.Compare(a.Class, b.Class), cmp.Compare(a.Designation, b.Designation), cmp.Compare(a.Function, b.Function), cmp.Compare(a.Key, b.Key))
	})
	rep.Unnamed = append(rep.Unnamed, unnamedFunctions(d)...)
	return rep
}

// unnamedFunctions are the functions without a name that hold elements, directly or in a connection of theirs; a
// function without elements is left out, an empty one is dropped with the next hierarchy edit.
func unnamedFunctions(d *Diagram) []NameItem {
	used := map[int]bool{}
	parent := map[int]int{}
	for _, f := range d.Functions {
		parent[f.ID] = f.Parent
	}
	for _, e := range d.Elements {
		if e.Function != 0 {
			used[e.Function] = true
			used[parent[e.Function]] = true
		}
	}
	var items []NameItem
	for i, f := range d.Functions {
		if strings.TrimSpace(f.Name) == "" && used[f.ID] {
			items = append(items, NameItem{Kind: "function", ID: f.ID, Index: i, Class: string(f.Kind), Designation: FunctionDesignation(d.Functions, f.ID)})
		}
	}
	return items
}
