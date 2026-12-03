package pscx

import (
	"slices"
	"strconv"

	"github.com/PVKonovalov/slddoc/internal/model"
)

// decisionRole marks the parameter sets recording what the import was told to do differently from the case.
const decisionRole = "import-decision"

// endMove is a line end connected to another bus than drawn.
type endMove struct {
	end      int
	from, to int // bus indexes
}

// namedEnds says which ends of a conflicting line to move, and to which bus, to connect it as its name says.
func (b *builder) namedEnds(c NameConflict) ([]endMove, bool) {
	byNumber := map[int][]int{}
	for i, bus := range b.t.Buses {
		if n, err := strconv.Atoi(trailing.FindString(bus.Name)); err == nil {
			byNumber[n] = append(byNumber[n], i)
		}
	}
	wanted := []int{c.NameBuses[0], c.NameBuses[1]}
	var wrong []int // line ends whose bus the name does not give
	for end, n := range c.DrawnBuses {
		if k := slices.Index(wanted, n); k >= 0 {
			wanted = slices.Delete(wanted, k, k+1)
		} else {
			wrong = append(wrong, end)
		}
	}
	if len(wrong) == 0 || len(wrong) != len(wanted) {
		return nil, false
	}
	var moves []endMove
	for i, end := range wrong {
		from, to := byNumber[c.DrawnBuses[end]], byNumber[wanted[i]]
		if len(from) != 1 || len(to) != 1 {
			return nil, false
		}
		moves = append(moves, endMove{end: end, from: from[0], to: to[0]})
	}
	return moves, true
}

// follow reconnects the lines the answers say to follow the name of.
func (b *builder) follow() {
	conflicts := b.t.NameConflicts()
	for _, key := range b.opt.Answers.FollowName {
		i := slices.IndexFunc(conflicts, func(c NameConflict) bool { return c.Line.Key == key })
		if i < 0 {
			b.report.warn("no line %s with a name conflict; the answer is ignored", key)
			continue
		}
		moves, ok := b.namedEnds(conflicts[i])
		if !ok {
			b.report.warn("line %s cannot follow its name: the buses it gives are not found; the drawing is kept", conflicts[i].Line.Name)
			continue
		}
		l := conflicts[i].Line
		for _, m := range moves {
			l.Ends[m.end].Net = b.t.Buses[m.to].Net
			b.moved[l] = append(b.moved[l], m)
			b.report.info("line %s: end %s moved from %s to %s, following its name", l.Name, l.Ends[m.end].Name,
				b.t.Buses[m.from].Name, b.t.Buses[m.to].Name)
		}
	}
}

// movedLeg is the path of a moved end: from the point of the new bus nearest to where the line was drawn to end.
func (b *builder) movedLeg(l *Line, m endMove) []model.Point {
	at := b.at(l.Ends[m.end].At)
	var best model.Point
	found := -1.0
	points := b.t.Buses[m.to].Points
	for i := 1; i < len(points); i++ {
		p, q := b.at(points[i-1]), b.at(points[i])
		near := model.Point{X: min(max(at.X, min(p.X, q.X)), max(p.X, q.X)), Y: min(max(at.Y, min(p.Y, q.Y)), max(p.Y, q.Y))}
		if d := (near.X-at.X)*(near.X-at.X) + (near.Y-at.Y)*(near.Y-at.Y); found < 0 || d < found {
			best, found = near, d
		}
	}
	return []model.Point{at, best}
}

func (b *builder) recordMoves(c *model.Connector, l *Line) {
	for _, m := range b.moved[l] {
		addSet(c.SourceParams, decisionRole, "name-conflict", Params{{"end", l.Ends[m.end].Name},
			{"fromBus", b.t.Buses[m.from].Name}, {"toBus", b.t.Buses[m.to].Name}})
	}
}
