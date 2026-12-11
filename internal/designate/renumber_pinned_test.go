package designate

import (
	"testing"

	"github.com/PVKonovalov/slddoc/internal/model"
)

func TestDesignate_RenumberKeepsPinned(t *testing.T) {
	b, _ := substation()
	apply(b.d, Designate(b.d, testOptions))
	var moved *model.Element
	var from, to int
	for i := range b.d.Elements {
		e := &b.d.Elements[i]
		if e.Function == 0 || e.Class != model.ClassBreaker {
			continue
		}
		if moved == nil {
			moved, from = e, e.Function
		} else if e.Function != from && to == 0 {
			to = e.Function
		}
	}
	if moved == nil || to == 0 {
		t.Fatal("test diagram has no two connections with breakers")
	}
	moved.Function, moved.Pinned = to, true
	for i := range b.d.Functions {
		if f := &b.d.Functions[i]; f.ID == to {
			f.Pinned, f.Code = true, "Q"
		}
	}
	opt := testOptions
	opt.Renumber = true
	p := Designate(b.d, opt)
	for _, r := range p.Rows {
		if r.Element == moved.ID && r.Function != to {
			t.Errorf("a pinned element stays in its connection: %+v", r)
		}
	}
	found := false
	for _, f := range p.Functions {
		if f.ID == to {
			found = true
			if !f.Pinned || f.Code != "Q" {
				t.Errorf("a pinned connection keeps its pin and code: %+v", f)
			}
		}
	}
	if !found {
		t.Error("a pinned connection is never dropped")
	}
}
