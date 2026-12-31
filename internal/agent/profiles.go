package agent

import "slices"

type effectSettings struct {
	Effect                   string
	Speed, Light, Sat, Angle int
}

var defaultEffect = effectSettings{Effect: "Vague", Speed: 14, Light: 80, Sat: 100}

func settingsOf(p Style) effectSettings {
	return effectSettings{p.Effect, p.Speed, p.Light, p.Sat, p.Angle}
}

func (e effectSettings) valid() bool {
	switch e.Effect {
	case "Vague", "Dégradé", "Fixe", "Respiration":
		return e.Speed >= 0 && e.Speed <= 100 && e.Angle >= 0 && e.Angle <= 360 && e.Light >= 0 && e.Light <= 100 && e.Sat >= 0 && e.Sat <= 100
	}
	return false
}

func (e effectSettings) applyTo(p *Style) {
	p.Effect, p.Speed, p.Light, p.Sat, p.Angle = e.Effect, e.Speed, e.Light, e.Sat, e.Angle
}

func preset(name string, colors ...string) Style {
	p := Style{Builtin: true, Name: name, Palette: colors}
	defaultEffect.applyTo(&p)
	return p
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

// A built-in's identity and palette are fixed. Its effect, app and favorite
// are local preferences. A legacy profile must match every setting.
func samePalette(a, b Style) bool {
	return a.Name == b.Name && slices.Equal(a.Palette, b.Palette)
}

// Keep personal profiles in order for foreground app matching. V2 stored
// the selected preset inline without a flag. Only an exact match is safe
// to fold into the catalog, and only when migrating a legacy file.
func (c *Config) restoreProfiles() {
	legacy := !slices.ContainsFunc(c.Profiles, func(p Style) bool { return p.Builtin })
	personal := make([]Style, 0, len(c.Profiles))
	selected := -1
	catalog := slices.Clone(defaults)
	active := c.Index
	for i, p := range c.Profiles {
		if legacy || p.Builtin {
			match := slices.IndexFunc(defaults, func(d Style) bool {
				if p.Builtin {
					return p.Name == d.Name
				}
				return samePalette(p, d) && settingsOf(p) == settingsOf(d) && p.App == d.App
			})
			if match >= 0 {
				d := &catalog[match]
				d.Favorite = p.Favorite
				d.App = p.App
				if settings := settingsOf(p); settings.valid() {
					settings.applyTo(d)
				}
			}
			if match >= 0 || p.Builtin {
				if i == active {
					selected = max(0, match)
				}
				continue
			}
		}
		if i == active {
			c.Index = len(personal)
		}
		personal = append(personal, p)
	}
	if selected >= 0 {
		c.Index = len(personal) + selected
	}
	for _, d := range catalog {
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
		if p.Builtin != (i >= n) {
			return false
		}
		if p.Builtin && (!samePalette(p, defaults[i-n]) || !settingsOf(p).valid()) {
			return false
		}
	}
	return true
}
