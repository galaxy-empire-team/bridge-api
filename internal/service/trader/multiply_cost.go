package trader

import "github.com/galaxy-empire-team/bridge-api/pkg/registry"

func multiplyCost(cost registry.Resources, count uint8) registry.Resources {
	multiplier := uint64(count)

	return registry.Resources{
		Metal:   cost.Metal * multiplier,
		Crystal: cost.Crystal * multiplier,
		Gas:     cost.Gas * multiplier,
		Matter:  cost.Matter * multiplier,
		Doreye:  cost.Doreye * multiplier,
	}
}
