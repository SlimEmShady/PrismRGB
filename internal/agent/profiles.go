package agent

import "slices"

func preset(name string, colors ...string) Style {
	return Style{Builtin: true, Name: name, Effect: "Vague", Palette: colors, Speed: 14, Light: 80, Sat: 100}
}

var defaults = []Style{
	preset("GTA Sunset", "#5020da", "#ad28fa", "#ff1985", "#ff5934", "#ffbd50"),
	preset("Miami Ice", "#304aff", "#26eeff", "#ff41bc"),
	preset("Boréale", "#2127a9", "#00cbb2", "#aaff9e"),
	preset("Endurance", "#0a3e5a", "#deb13e"),
	preset("Spectre", "#ff0025", "#ffcc00", "#26fb6a", "#00d9ff", "#722bff", "#ff008c"),
	preset("Neon Tokyo", "#10006f", "#771aff", "#ff0088", "#00eaff"),
	preset("Ocean", "#001655", "#005bdb", "#00c7ed", "#65ffe0"),
	preset("Lava", "#540014", "#dd1010", "#ff6200", "#ffcb49"),
	preset("Sakura", "#6a287d", "#ec629f", "#ffd0dd", "#fff1ea"),
	preset("Matrix", "#00160b", "#005a28", "#00ed49", "#aaffad"),
	preset("Galaxy", "#11073d", "#4934c4", "#9835da", "#ff72be"),
	preset("Glacier", "#123588", "#318aff", "#93edff", "#f0fbff"),
	preset("Toxic", "#5700a6", "#a412ee", "#bfff00", "#38dd23"),
	preset("Ember", "#480016", "#b61525", "#ff5b29", "#ffac73"),
	preset("Synthwave", "#21004e", "#fe17b6", "#ff7952", "#ffe367"),
}

func sameProfile(a, b Style) bool {
	return a.Name == b.Name && a.Effect == b.Effect && a.App == b.App &&
		a.Speed == b.Speed && a.Light == b.Light && a.Sat == b.Sat && a.Angle == b.Angle &&
		slices.Equal(a.Palette, b.Palette)
}

// Personal profiles stay first, preserving their order and application priority.
// Only collapse an unchanged legacy starter. A name match alone is insufficient.
func (c *Config) restoreProfiles() {
	personal := make([]Style, 0, len(c.Profiles))
	selected := -1
	for i, p := range c.Profiles {
		if p.Builtin || (len(c.Profiles) == 1 && sameProfile(p, defaults[0])) {
			if i == c.Index {
				selected = max(0, slices.IndexFunc(defaults, func(d Style) bool { return d.Name == p.Name }))
			}
			continue
		}
		if i == c.Index {
			c.Index = len(personal)
		}
		personal = append(personal, p)
	}
	if selected >= 0 {
		c.Index = len(personal) + selected
	}
	for _, d := range defaults {
		d.Palette = slices.Clone(d.Palette)
		personal = append(personal, d)
	}
	c.Profiles = personal
}

func (c Config) hasDefaults() bool {
	n := len(c.Profiles) - len(defaults)
	if n < 0 || n > 64 {
		return false
	}
	for i, p := range c.Profiles {
		if p.Builtin != (i >= n) || (p.Builtin && !sameProfile(p, defaults[i-n])) {
			return false
		}
	}
	return true
}
