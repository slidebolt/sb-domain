package domain

import (
	"reflect"
	"testing"
)

func TestLightCommandHoldAspects(t *testing.T) {
	cases := []struct {
		cmd  interface{ HoldAspects() []string }
		want []string
	}{
		{LightTurnOn{}, []string{AspectPower}},
		{LightTurnOff{}, []string{AspectPower}},
		{LightSetBrightness{Brightness: 10}, []string{AspectBrightness}},
		{LightSetRGB{R: 1}, []string{AspectColor}},
		{LightSetRGB{R: 1, Brightness: 50}, []string{AspectColor, AspectBrightness}},
		{LightSetColorTemp{Mireds: 370, Brightness: 64}, []string{AspectColor, AspectBrightness}},
		{LightSetEffect{Effect: "x"}, []string{AspectEffect}},
	}
	for _, c := range cases {
		if got := c.cmd.HoldAspects(); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%T aspects = %v, want %v", c.cmd, got, c.want)
		}
	}
}

func TestHoldStateFields(t *testing.T) {
	fields, all := HoldStateFields("light", []string{AspectColor})
	if all || !reflect.DeepEqual(fields, []string{"colorMode", "rgb", "rgbw", "rgbww", "hs", "xy", "temperature", "white"}) {
		t.Fatalf("color fields = %v all=%v", fields, all)
	}
	if _, all := HoldStateFields("light", []string{AspectAll}); !all {
		t.Fatal("* should hold the whole state")
	}
	if _, all := HoldStateFields("switch", []string{AspectPower}); !all {
		t.Fatal("types without a table are held whole")
	}
}
