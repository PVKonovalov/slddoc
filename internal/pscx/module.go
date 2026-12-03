package pscx

import (
	"fmt"
	"slices"
)

const (
	xnodeDefn = "master:xnode"
	// moduleGap separates the blocks of flattened modules, in PSCAD units.
	moduleGap = 5 * pscadGrid
	maxDepth  = 16
)

// Module is a flattened module: the component that stood for it and the connection points inside it.
type Module struct {
	User  *User
	Nodes []*User
}

// holdsEquipment says the canvas has busbars or components that connect electrically, grounds aside.
func holdsEquipment(table PortTable, c *Canvas) bool {
	return slices.ContainsFunc(c.Wires, func(w *Wire) bool { return w.Class == "Bus" }) ||
		slices.ContainsFunc(c.Users, func(u *User) bool {
			entry := table[u.Defn]
			return len(entry.Ports) > 0 && !entry.Ground
		})
}

// extent is the box around everything drawn on the canvas.
func extent(c *Canvas) (lo, hi Point) {
	first := true
	add := func(p Point) {
		if first {
			lo, hi, first = p, p, false
		}
		lo, hi = Point{min(lo.X, p.X), min(lo.Y, p.Y)}, Point{max(hi.X, p.X), max(hi.Y, p.Y)}
	}
	for _, w := range c.Wires {
		for _, p := range w.Points() {
			add(p)
		}
	}
	for _, u := range c.Users {
		add(Point{u.X, u.Y})
	}
	for _, s := range c.Stickies {
		add(Point{s.X, s.Y})
	}
	return lo, hi
}

// flatten returns the main canvas with the contents of every module that holds equipment put in a block of its own to
// the right, and the pairs of points to join: each module port with its node inside.
func (t *Topology) flatten(c *Case, table PortTable) (*Canvas, [][2]Point, error) {
	main, err := c.Main()
	if err != nil {
		return nil, nil, err
	}
	out := &Canvas{Class: main.Class, Wires: slices.Clone(main.Wires), Stickies: slices.Clone(main.Stickies)}
	var links [][2]Point
	lo, hi := extent(main)
	right := hi.X
	depth := map[*User]int{}
	queue := slices.Clone(main.Users)
	for i := 0; i < len(queue); i++ {
		u := queue[i]
		lib, name := u.Split()
		def := c.Definition(name)
		if lib != c.Name || def == nil || def.Canvas == nil || !holdsEquipment(table, def.Canvas) {
			out.Users = append(out.Users, u)
			continue
		}
		if depth[u] >= maxDepth {
			return nil, nil, fmt.Errorf("pscx: modules nest deeper than %d at %s", maxDepth, u.Defn)
		}
		inLo, inHi := extent(def.Canvas)
		snap := func(v int) int { return (v + pscadGrid - 1) / pscadGrid * pscadGrid }
		offset := Point{snap(right + moduleGap - inLo.X), snap(lo.Y - inLo.Y)}
		right = offset.X + inHi.X
		module := &Module{User: u}
		t.Flattened = append(t.Flattened, module)
		prefix := u.Key() + "/"
		for _, in := range def.Canvas.Users {
			copied := *in
			copied.key = prefix + in.Key()
			copied.X, copied.Y = in.X+offset.X, in.Y+offset.Y
			if in.Defn != xnodeDefn {
				depth[&copied] = depth[u] + 1
				queue = append(queue, &copied)
				continue
			}
			module.Nodes = append(module.Nodes, &copied)
			for _, p := range def.ElectricalPorts() {
				if p.Name == in.Params.Get("Name") {
					o := Orient(Point{p.X, p.Y}, u.Orient)
					links = append(links, [2]Point{{u.X + o.X, u.Y + o.Y}, {copied.X, copied.Y}})
				}
			}
		}
		for _, w := range def.Canvas.Wires {
			copied := *w
			copied.key = prefix + wireKey(w)
			copied.X, copied.Y = w.X+offset.X, w.Y+offset.Y
			out.Wires = append(out.Wires, &copied)
		}
		for _, s := range def.Canvas.Stickies {
			copied := *s
			copied.X, copied.Y = s.X+offset.X, s.Y+offset.Y
			out.Stickies = append(out.Stickies, &copied)
		}
	}
	return out, links, nil
}
