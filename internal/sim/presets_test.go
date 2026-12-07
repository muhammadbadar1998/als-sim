package sim_test

import (
	"testing"

	"github.com/muhammadbadar1998/als-sim/internal/bio"
	"github.com/muhammadbadar1998/als-sim/internal/engine"
	"github.com/muhammadbadar1998/als-sim/internal/sim"
)

func TestPresetsValid(t *testing.T) {
	list := sim.Presets()
	if len(list) < 7 {
		t.Fatalf("presets: got %d want at least 7", len(list))
	}
	specs := bio.New().ParamSpecs()
	seen := make(map[string]bool, len(list))
	for _, p := range list {
		if p.Name == "" || p.Label == "" || p.Description == "" {
			t.Fatalf("preset has empty metadata: %+v", p)
		}
		if seen[p.Name] {
			t.Fatalf("duplicate preset name %q", p.Name)
		}
		seen[p.Name] = true
		if err := engine.ValidateParams(specs, p.Params()); err != nil {
			t.Fatalf("preset %q produces invalid params: %v", p.Name, err)
		}
	}
	for _, name := range []string{
		"baseline",
		"stmn2-loss",
		"snph-brake",
		"stmn2-loss-snph-release",
		"stmn2-loss-snph-brake",
		"stmn2-rescue-snph-brake",
		"dual-rescue",
	} {
		if !seen[name] {
			t.Errorf("missing preset %q", name)
		}
	}
	if _, ok := sim.PresetByName("not-a-preset"); ok {
		t.Fatal("PresetByName accepted an unknown name")
	}
}

func TestPresetParamsOverrideDefaults(t *testing.T) {
	dual, ok := sim.PresetByName("dual-rescue")
	if !ok {
		t.Fatal("dual-rescue preset missing")
	}
	p := dual.Params()
	if p[bio.KeySTMN2] != 0.80 {
		t.Fatalf("stmn2: got %v want 0.80", p[bio.KeySTMN2])
	}
	if p[bio.KeySNPHAnchor] != 0.20 || p[bio.KeySNPHRelease] != 0.40 {
		t.Fatalf("snph overrides wrong: %+v", p)
	}
	defaults := bio.New().DefaultParams()
	if p[bio.KeyAxonLength] != defaults[bio.KeyAxonLength] {
		t.Fatalf("geometry not reset to default: %v", p[bio.KeyAxonLength])
	}

	base, ok := sim.PresetByName("baseline")
	if !ok {
		t.Fatal("baseline preset missing")
	}
	bp := base.Params()
	for k, v := range defaults {
		if bp[k] != v {
			t.Fatalf("baseline differs from defaults at %q: %v != %v", k, bp[k], v)
		}
	}
}

func TestPresetCopiesAreIndependent(t *testing.T) {
	first, _ := sim.PresetByName("dual-rescue")
	first.Overrides[bio.KeySTMN2] = 0.99
	second, _ := sim.PresetByName("dual-rescue")
	if second.Overrides[bio.KeySTMN2] != 0.80 {
		t.Fatalf("preset map aliased: %v", second.Overrides[bio.KeySTMN2])
	}

	params := second.Params()
	params[bio.KeySTMN2] = 0.5
	again := second.Params()
	if again[bio.KeySTMN2] != 0.80 {
		t.Fatalf("Params returned an aliased map: %v", again[bio.KeySTMN2])
	}

	list := sim.Presets()
	for i := range list {
		if list[i].Name == "dual-rescue" {
			list[i].Overrides[bio.KeySTMN2] = 0.0
		}
	}
	refreshed := sim.Presets()
	for _, p := range refreshed {
		if p.Name == "dual-rescue" && p.Overrides[bio.KeySTMN2] != 0.80 {
			t.Fatalf("Presets list exposed mutable overrides: %v", p.Overrides[bio.KeySTMN2])
		}
	}
}
