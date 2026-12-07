package sim

import (
	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
)

type registration struct {
	info engine.ModuleInfo
	new  func() engine.SimModule
}

var registry = []registration{
	{
		info: bio.New().Info(),
		new:  func() engine.SimModule { return bio.New() },
	},
}

// AllInfos returns module metadata in display order.
func AllInfos() []engine.ModuleInfo {
	out := make([]engine.ModuleInfo, len(registry))
	for i, r := range registry {
		out[i] = r.info
	}
	return out
}

// NewModule constructs a module by ID.
func NewModule(id engine.ModuleID) (engine.SimModule, bool) {
	for _, r := range registry {
		if r.info.ID == id {
			return r.new(), true
		}
	}
	return nil, false
}

// IDs returns the registered module identifiers.
func IDs() []engine.ModuleID {
	out := make([]engine.ModuleID, len(registry))
	for i, r := range registry {
		out[i] = r.info.ID
	}
	return out
}

// Name returns a module display name.
func Name(id engine.ModuleID) string {
	for _, r := range registry {
		if r.info.ID == id {
			return r.info.Name
		}
	}
	return string(id)
}
