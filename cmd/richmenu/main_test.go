package main

import "testing"

func validMenu() *menu {
	return &menu{
		Size:        size{Width: 2500, Height: 1686},
		Selected:    true,
		Name:        "SPIDER_BOT_MAIN",
		ChatBarText: "เมนู",
		Areas: []area{
			{Bounds: bounds{X: 0, Y: 0, Width: 833, Height: 843}, Action: action{Type: "message", Text: "สมัคร"}},
			{Bounds: bounds{X: 833, Y: 0, Width: 834, Height: 843}, Action: action{Type: "message", Text: "ต่ออายุ"}},
			{Bounds: bounds{X: 1667, Y: 843, Width: 833, Height: 843}, Action: action{Type: "uri", URI: "https://id-verifyth.com"}},
		},
	}
}

func TestValidateMenuAcceptsValidDefinition(t *testing.T) {
	if err := validateMenu(validMenu()); err != nil {
		t.Fatalf("valid menu rejected: %v", err)
	}
}

func TestValidateMenuRejects(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*menu)
	}{
		{"wrong canvas size", func(m *menu) { m.Size = size{Width: 1000, Height: 1000} }},
		{"no areas", func(m *menu) { m.Areas = nil }},
		{"too many areas", func(m *menu) {
			m.Areas = make([]area, 21)
			for i := range m.Areas {
				m.Areas[i] = area{Bounds: bounds{Width: 10, Height: 10}, Action: action{Type: "message", Text: "x"}}
			}
		}},
		{"area outside canvas", func(m *menu) {
			m.Areas[0].Bounds = bounds{X: 2400, Y: 1600, Width: 833, Height: 843}
		}},
		{"zero width area", func(m *menu) { m.Areas[0].Bounds.Width = 0 }},
		{"unsupported action", func(m *menu) { m.Areas[0].Action = action{Type: "telepathy"} }},
		{"message without text", func(m *menu) { m.Areas[0].Action = action{Type: "message"} }},
		{"uri without uri", func(m *menu) { m.Areas[2].Action = action{Type: "uri"} }},
		{"missing name", func(m *menu) { m.Name = "" }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := validMenu()
			tc.mutate(m)
			if err := validateMenu(m); err == nil {
				t.Fatalf("expected validation error for %q", tc.name)
			}
		})
	}
}
