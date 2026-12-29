package seriesreactor

import (
	"slices"
	"testing"

	"github.com/PVKonovalov/slddoc/internal/model"
)

// element is an element of class c with a port on each of nodes.
func element(id int, c model.Class, nodes ...int) model.Element {
	e := model.Element{ID: id, Class: c}
	for i, n := range nodes {
		e.Ports = append(e.Ports, model.Port{Name: string(rune('1' + i)), Node: n})
	}
	return e
}

func wire(kind model.ConnectorKind, from, to int) model.Connector {
	return model.Connector{Kind: kind, From: from, To: to}
}

// The reactor (id 1) is fed from a busbar on node 10; below it is node 20, and nodes 30 and 40 hang under that.
func TestCheck(t *testing.T) {
	feed := []model.Element{element(2, model.ClassBusBarSection, 10)}
	open, closed := 0, 1
	switchAt := func(c model.Class, state *int, nodes ...int) model.Element {
		e := element(3, c, nodes...)
		e.State = state
		return e
	}
	cases := []struct {
		name  string
		below []model.Element
		wires []model.Connector
		want  bool
	}{
		{name: "ground", below: []model.Element{element(4, model.ClassGround, 20)}, want: true},
		{name: "ground switch open", below: []model.Element{switchAt(model.ClassGroundSwitch, &open, 20)}, want: true},
		{name: "ground switch closed", below: []model.Element{switchAt(model.ClassGroundSwitch, &closed, 20)}, want: true},
		{name: "short-circuiter", below: []model.Element{element(4, model.ClassShortCircuiter, 20)}, want: true},
		{name: "disconnector open and ground", below: []model.Element{switchAt(model.ClassDisconnector, &open, 20, 30), element(4, model.ClassGround, 30)}, want: true},
		{name: "disconnector closed and ground", below: []model.Element{switchAt(model.ClassDisconnector, &closed, 20, 30), element(4, model.ClassGround, 30)}, want: true},
		{name: "sectionalizer, current transformer and ground", below: []model.Element{element(3, model.ClassSectionalizer, 20, 30), element(5, model.ClassCurrentTransformer, 30, 40), element(4, model.ClassGround, 40)}, want: true},
		{name: "buswork, junction and ground", below: []model.Element{element(3, model.ClassJunctionPoint, 30), element(4, model.ClassGround, 30)}, wires: []model.Connector{wire(model.KindBusWork, 20, 30)}, want: true},
		{name: "ground beside an arrester and a voltage transformer", below: []model.Element{element(3, model.ClassSurgeArrester, 20), element(5, model.ClassVoltageTransformer, 20), element(4, model.ClassGround, 20)}, want: true},
		{name: "nothing"},
		{name: "a switch to nothing", below: []model.Element{element(3, model.ClassDisconnector, 20, 30)}},
		{name: "an arrester alone", below: []model.Element{element(3, model.ClassSurgeArrester, 20)}},
		{name: "busbar with a ground switch", below: []model.Element{element(3, model.ClassBusBarSection, 20), element(4, model.ClassGroundSwitch, 20)}},
		{name: "line with a ground switch", below: []model.Element{element(4, model.ClassGroundSwitch, 20)}, wires: []model.Connector{wire(model.KindOverheadLine, 20, 30)}},
		{name: "cable and ground", below: []model.Element{element(4, model.ClassGround, 20)}, wires: []model.Connector{wire(model.KindCableLine, 20, 30)}},
		{name: "link to object and ground", below: []model.Element{element(4, model.ClassGround, 20)}, wires: []model.Connector{wire(model.KindLinkToObject, 20, 30)}},
		{name: "load", below: []model.Element{element(3, model.ClassLoad, 20)}},
		{name: "load beside a ground", below: []model.Element{element(3, model.ClassLoad, 20), element(4, model.ClassGround, 20)}},
		{name: "shunt reactor on the busbar", below: []model.Element{element(3, model.ClassBusBarSection, 20), element(4, model.ClassReactorShunt, 20)}},
	}
	for _, c := range cases {
		for _, class := range []model.Class{model.ClassReactor, model.ClassChokeCoil} {
			for _, ports := range [][]int{{10, 20}, {20, 10}} {
				d := &model.Diagram{
					Elements:   append(append([]model.Element{element(1, class, ports...)}, feed...), c.below...),
					Connectors: c.wires,
				}
				var want []int
				if c.want {
					want = []int{1}
				}
				if got := Check(d); !slices.Equal(got, want) {
					t.Errorf("%s, %s, ports %v: %v, want %v", c.name, class, ports, got, want)
				}
			}
		}
	}
}

func TestCheckSides(t *testing.T) {
	for _, c := range []struct {
		name     string
		elements []model.Element
		want     []int
	}{
		{name: "open end above a ground", elements: []model.Element{element(1, model.ClassReactor, 10, 20), element(2, model.ClassGround, 20)}, want: []int{1}},
		{name: "unconnected port above a ground", elements: []model.Element{element(1, model.ClassReactor, 0, 20), element(2, model.ClassGround, 20), element(3, model.ClassLoad, 0)}, want: []int{1}},
		{name: "ground on both sides", elements: []model.Element{element(1, model.ClassReactor, 10, 20), element(2, model.ClassGround, 10), element(3, model.ClassGround, 20)}},
		{
			name: "in a chain only the reactor next to the ground",
			elements: []model.Element{
				element(1, model.ClassBusBarSection, 10), element(2, model.ClassReactor, 10, 20), element(3, model.ClassChokeCoil, 20, 30),
				element(4, model.ClassReactor, 30, 40), element(5, model.ClassGround, 40),
			},
			want: []int{4},
		},
		{
			name: "bypassed reactor in a line",
			elements: []model.Element{
				element(1, model.ClassBusBarSection, 10), element(2, model.ClassReactor, 10, 20), element(3, model.ClassDisconnector, 10, 20),
				element(4, model.ClassGroundSwitch, 20),
			},
		},
	} {
		if got := Check(&model.Diagram{Elements: c.elements}); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
