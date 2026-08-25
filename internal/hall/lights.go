package hall

import (
	"strconv"

	"elevatorcontrol/internal/model"
)

func lightKey(floor int, dir model.Direction) string {
	return strconv.Itoa(floor) + "-" + dir.String()
}

func RefreshLights(p *Panel, calls []model.HallCall) {
	active := make(map[string]bool)
	for _, c := range calls {
		if c.State != model.CallServed {
			active[lightKey(c.Floor, c.Direction)] = true
		}
	}
	for _, c := range calls {
		if active[lightKey(c.Floor, c.Direction)] {
			p.Announce(0, c.Floor, c.Direction)
		}
	}
}
