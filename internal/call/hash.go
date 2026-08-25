package call

import (
	"strconv"

	"github.com/cespare/xxhash/v2"

	"elevatorcontrol/internal/model"
)

func Fingerprint(floor int, dir model.Direction) uint64 {
	return xxhash.Sum64String(strconv.Itoa(floor) + ":" + dir.String())
}

func CallKey(id int) uint64 {
	return xxhash.Sum64String(strconv.Itoa(id) + "-call")
}
