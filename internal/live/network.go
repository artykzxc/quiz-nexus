package live

import "slices"

type Network struct {
	Address string `json:"address"`
	Label   string `json:"label"`
	Kind    string `json:"kind"`
}

// Keep an explicit choice while it exists. Never invalidate an invitation
// solely because the OS changed interface enumeration order.
func (r *Room) UpdateNetworks(networks []Network) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(networks) == 0 || slices.Equal(r.networks, networks) {
		return
	}
	r.networks = slices.Clone(networks)
	if len(r.virtual) == 0 && r.session != nil && r.session.View("").Phase == "lobby" {
		best := networks[0].Address
		for _, n := range networks {
			if n.Address == r.selected && (r.manual || len(r.connections) > 0) {
				best = r.selected
				break
			}
		}
		if best != r.selected {
			r.manual = false
			r.networkChanged = true
			r.invite(best)
		}
	}
	r.signal()
}
