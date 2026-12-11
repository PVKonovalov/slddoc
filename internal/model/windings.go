package model

// WindingSlots returns, for each winding position of transformer e (at least 2), the zero-based drawing slot of its
// circle and lead: TransformerWinding.Slot, or the position itself when that is 0. Slots that are not a permutation
// of 0..count-1 (out of range or repeated) are ignored as a whole: every winding is drawn in its own position.
func WindingSlots(e Element) []int {
	count := max(len(e.Windings), 2)
	slots := make([]int, count)
	taken := make([]bool, count)
	valid := true
	for i := range slots {
		s := i
		if i < len(e.Windings) && e.Windings[i].Slot != 0 {
			s = e.Windings[i].Slot - 1
		}
		if s < 0 || s >= count || taken[s] {
			valid = false
			break
		}
		slots[i], taken[s] = s, true
	}
	if !valid {
		for i := range slots {
			slots[i] = i
		}
	}
	return slots
}

// WindingAtSlot is the inverse of WindingSlots: the winding position drawn in each slot.
func WindingAtSlot(slots []int) []int {
	out := make([]int, len(slots))
	for i, s := range slots {
		out[s] = i
	}
	return out
}

// SetWindingSlots writes slots (as WindingSlots returns them) into e's windings, leaving 0 where a winding is drawn in
// its own position, so a transformer drawn in order carries no slot at all.
func SetWindingSlots(e *Element, slots []int) {
	for i := range e.Windings {
		e.Windings[i].Slot = 0
		if i < len(slots) && slots[i] != i {
			e.Windings[i].Slot = slots[i] + 1
		}
	}
}
