package pscx

import "slices"

type wireStep struct {
	to Point
	// meter is the component in series this step passes through, nil along a wire.
	meter *Component
}

// walk follows the wires from start to the nearest point where end succeeds. end returns the point to finish at,
// which may lie on the last segment short of its far vertex.
func (t *Topology) walk(start Point, end func(from, at Point) (Point, bool)) (path []Point, meters []*Component, ok bool) {
	type visit struct {
		at    Point
		prev  int
		meter *Component
	}
	queue := []visit{{at: start, prev: -1}}
	seen := map[Point]bool{start: true}
	trace := func(i int, last Point) ([]Point, []*Component) {
		out := []Point{last}
		var through []*Component
		for ; i >= 0; i = queue[i].prev {
			if queue[i].at != out[len(out)-1] {
				out = append(out, queue[i].at)
			}
			if m := queue[i].meter; m != nil {
				through = append(through, m)
			}
		}
		slices.Reverse(out)
		return out, through
	}
	if at, found := end(start, start); found {
		return []Point{at}, nil, true
	}
	for i := 0; i < len(queue); i++ {
		from := queue[i].at
		for _, s := range t.wires[from] {
			if at, found := end(from, s.to); found {
				path, meters = trace(i, at)
				if s.meter != nil {
					meters = append(meters, s.meter)
				}
				return path, meters, true
			}
			if !seen[s.to] {
				seen[s.to] = true
				queue = append(queue, visit{at: s.to, prev: i, meter: s.meter})
			}
		}
	}
	return nil, nil, false
}

// pathToBus traces a port to the busbar of its node: the drawn path, the bus's index and the meters passed.
func (t *Topology) pathToBus(start Point) (path []Point, bus int, meters []*Component, ok bool) {
	path, meters, ok = t.walk(start, func(from, at Point) (Point, bool) {
		// A wire running across a bus meets it where it crosses.
		for i, b := range t.Buses {
			for k := 1; k < len(b.Points); k++ {
				seg := [2]Point{b.Points[k-1], b.Points[k]}
				if from != at && crosses([2]Point{from, at}, seg) && !onPath(from, seg[:]) {
					bus = i
					if from.Y == at.Y {
						return Point{seg[0].X, from.Y}, true
					}
					return Point{from.X, seg[0].Y}, true
				}
			}
			if onPath(at, b.Points) {
				bus = i
				return at, true
			}
		}
		return Point{}, false
	})
	return path, bus, meters, ok
}
