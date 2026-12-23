package main

import (
	"testing"

	"candle/lang"
)

func TestAboutGoStonks(t *testing.T) {
	for _, tc := range []struct{ tag, heading string }{
		{"en", "Customizations"},
		{"th", "ส่วนปรับแต่งของรุ่นนี้"},
	} {
		t.Run(tc.tag, func(t *testing.T) {
			lang.Set(tc.tag)
			defer lang.Set("")
			a := testApp()
			a.openAbout()
			tt := newTester(a, tc.tag == "th")
			defer tt.Close()
			tt.Frame()
			tt.Frame()
			shot(t, tt, "about-"+tc.tag)
			for _, caption := range []string{"Updates", "Check for updates", "New versions", "อัปเดต", "ตรวจหาอัปเดต", "เวอร์ชันใหม่"} {
				if tt.HasText(caption) {
					t.Errorf("unexpected updater text %q", caption)
				}
			}
			if !tt.HasExactText("Go Stonks 📈") || !tt.HasExactText("Buy High. Sell Low. Repeat.") || tt.HasText("OpenBar") {
				t.Error("unexpected app name or tagline")
			}
			if !tt.HasText("MIT License") {
				t.Error("missing license information")
			}
			if !tt.HasExactText(tc.heading) || !tt.HasExactText("Copyright © 2026 UNKNOWS") || tt.HasText("GitHub") || tt.HasText("margbug01") {
				t.Errorf("expected UNKNOWS credit under %q with no updater or repository link", tc.heading)
			}
		})
	}
}
