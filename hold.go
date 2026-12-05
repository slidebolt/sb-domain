package domain

// Holds let a running script own some aspects of an entity (for a light:
// power, brightness, color, effect). While held, commands from anyone else
// that touch a held aspect are refused, and state changes confined to held
// aspects are stored but not published. See sb-storage-server (holds) and
// sb-messenger-sdk (command gate).

const (
	AspectPower      = "power"
	AspectBrightness = "brightness"
	AspectColor      = "color"
	AspectEffect     = "effect"
	// AspectAll holds every aspect, or marks a command as touching everything.
	AspectAll = "*"
)

// holdStateFields maps entity type → aspect → the state JSON fields it covers.
// Types not listed are held whole.
var holdStateFields = map[string]map[string][]string{
	"light": {
		AspectPower:      {"power"},
		AspectBrightness: {"brightness"},
		AspectColor:      {"colorMode", "rgb", "rgbw", "rgbww", "hs", "xy", "temperature", "white"},
		AspectEffect:     {"effect"},
	},
}

// HoldStateFields returns the state fields covered by the given aspects of an
// entity type. all is true when the whole state is covered (AspectAll held,
// or the type has no aspect table).
func HoldStateFields(entityType string, aspects []string) (fields []string, all bool) {
	table, ok := holdStateFields[entityType]
	if !ok {
		return nil, true
	}
	for _, a := range aspects {
		if a == AspectAll {
			return nil, true
		}
		fields = append(fields, table[a]...)
	}
	return fields, false
}

// withBrightness adds the brightness aspect when a color command also sets it.
func withBrightness(aspects []string, brightness int) []string {
	if brightness > 0 {
		return append(aspects, AspectBrightness)
	}
	return aspects
}

// HoldAspects reports which aspects each light command touches. Commands
// without this method are treated as touching every aspect.
func (LightTurnOn) HoldAspects() []string  { return []string{AspectPower} }
func (LightTurnOff) HoldAspects() []string { return []string{AspectPower} }
func (LightSetBrightness) HoldAspects() []string {
	return []string{AspectBrightness}
}
func (c LightSetColorTemp) HoldAspects() []string {
	return withBrightness([]string{AspectColor}, c.Brightness)
}
func (c LightSetRGB) HoldAspects() []string {
	return withBrightness([]string{AspectColor}, c.Brightness)
}
func (c LightSetRGBW) HoldAspects() []string {
	return withBrightness([]string{AspectColor}, c.Brightness)
}
func (c LightSetRGBWW) HoldAspects() []string {
	return withBrightness([]string{AspectColor}, c.Brightness)
}
func (c LightSetHS) HoldAspects() []string {
	return withBrightness([]string{AspectColor}, c.Brightness)
}
func (c LightSetXY) HoldAspects() []string {
	return withBrightness([]string{AspectColor}, c.Brightness)
}
func (LightSetWhite) HoldAspects() []string  { return []string{AspectColor} }
func (LightSetEffect) HoldAspects() []string { return []string{AspectEffect} }
