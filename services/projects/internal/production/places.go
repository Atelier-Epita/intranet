package production

import (
	"cmp"
	"maps"
	"slices"
)

func heldKey(base, line string) string { return base + "|" + line }

// samePiece reports whether it can become what l sells: another product is another piece, with its own
// tasks.
func samePiece(it *Item, l Line) bool { return it.ProductID == "" || it.ProductID == l.ProductID }

// advance ranks the items competing for the places of a line, the ones to keep first.
func (y *syncer) advance(it *Item) int {
	switch {
	case !it.Live():
		return 4
	case it.Overall == ItemDone:
		return 0
	case it.Status == ItemDone:
		return 1
	case y.c.started(it):
		return 2
	}
	return 3
}

// assign gives the n places of a line to the items already there, the most advanced first, and
// returns the item of each place (nil when it has to be made). Items keep their rank when they can.
// Nobody loses work: the items left out are cancelled only when nobody started them, the others move
// after the places of the line.
func (y *syncer) assign(l Line, base string, n int) []*Item {
	places := make([]*Item, n)
	held := y.held[heldKey(base, l.LineID)]
	next := n
	order := map[*Item]int{}
	for _, it := range held {
		next = max(next, it.Index)
		order[it] = y.advance(it)
	}
	slices.SortFunc(held, func(a, b *Item) int {
		return cmp.Or(cmp.Compare(order[a], order[b]), cmp.Compare(a.Index, b.Index), cmp.Compare(a.ID, b.ID))
	})
	var moving []*Item
	chosen := 0
	for _, it := range held {
		switch {
		case samePiece(it, l) && chosen < n:
			chosen++
			if it.Index >= 1 && it.Index <= n {
				places[it.Index-1] = it
			} else {
				moving = append(moving, it)
			}
		case !it.Live() || !y.c.started(it):
			y.giveUp(it)
		case it.Index <= n:
			next++
			y.c.move(it, slotOf(base, l.LineID, next), next)
		}
	}
	for _, it := range moving {
		i := slices.Index(places, nil)
		places[i] = it
		y.c.move(it, slotOf(base, l.LineID, i+1), i+1)
	}
	return places
}

// giveUp frees the place of an item nobody has to make any more: cancelled with its options, or
// already failed.
func (y *syncer) giveUp(it *Item) {
	if it.Live() {
		n := y.c.cancel(it, "order")
		y.res.Cancelled += n
		y.total -= n
		return
	}
	it.Slot = ""
	y.c.touch(it)
	y.total--
}

// surplus gives up what the order no longer asks for. The items somebody worked on, or on their
// options, are kept, marked and counted.
func (y *syncer) surplus() {
	for _, id := range slices.Sorted(maps.Keys(y.c.items)) {
		it := y.c.items[id]
		if it.Slot == "" {
			continue
		}
		extra := !y.placed[id]
		if extra {
			alone := it.HostID == "" || y.placed[it.HostID] // the options of an extra item follow it
			if !it.Live() || alone && !y.c.started(it) {
				y.giveUp(it)
				continue
			}
			if alone {
				y.res.Kept++
			}
		}
		if it.Surplus != extra {
			it.Surplus = extra
			y.c.touch(it)
		}
	}
}
