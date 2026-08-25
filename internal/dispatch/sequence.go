package dispatch

func (d *Dispatcher) Resequence(cabinID int) ([]int, bool) {
	snap, ok := d.cabins.Current(cabinID)
	if !ok {
		return nil, false
	}
	ordered := d.cabins.OrderStops(cabinID, snap.Floor, snap.Direction)
	if len(ordered) == 0 {
		return nil, false
	}
	if err := d.cabins.ApplySequence(cabinID, ordered); err != nil {
		return nil, false
	}
	return ordered, true
}

func (d *Dispatcher) OrderOnly(cabinID int) ([]int, bool) {
	snap, ok := d.cabins.Current(cabinID)
	if !ok {
		return nil, false
	}
	return d.cabins.OrderStops(cabinID, snap.Floor, snap.Direction), true
}
