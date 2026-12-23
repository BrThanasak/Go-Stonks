package main

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"candle/lang"
)

// appVersion is the version of mygo.json, which go build leaves out.
func appVersion() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	return lang.T("开发版")
}

// openAbout shows the About page in Settings.
func (a *application) openAbout() {
	defer a.publishUI()
	if a.indList || a.indDialog {
		return
	}
	if !a.dialog {
		a.openSettings()
	}
	for i, pg := range settingsPages {
		if pg.label == "关于" {
			a.page = i
		}
	}
}

// aboutPage identifies this build.
func (a *application) aboutPage(t *ui.Theme, _ palette) {
	ui.Text("Go Stonks 📈").Style(s.FontSize(21), s.FontWeight(700), s.TextColor(t.Text), s.Padding(20, 0, 2, 0))
	ui.Text("Buy High. Sell Low. Repeat.").Style(s.FontSize(14), s.FontWeight(500), s.TextColor(t.Text), s.Padding(0, 0, 10, 0))
	ui.Text(lang.F("版本 %s", appVersion()) + "  ·  MIT License").Style(s.FontSize(13))
	ui.Text(lang.T("照着 TradingView 做的 K 线图，行情来自 Binance、Bybit、MEXC、Bitget、Hyperliquid、Bitstamp、Yahoo，以及 Yahoo 不可用时的新浪 / Naver / Cboe 备用源。和 TradingView、Binance、Bybit、MEXC、Bitget、Hyperliquid、Bitstamp、Yahoo 都没有关系，也不构成任何投资建议")).Style(s.FontSize(12), s.TextColor(t.TextMuted), s.MaxWidth(noteW), s.Padding(3, 0, 0, 0))
	section(t, "本版定制内容")
	ui.Text("Copyright © 2026 UNKNOWS").Style(s.FontSize(15), s.FontWeight(600), s.TextColor(t.Text), s.Padding(2, 0, 4, 0))
	ui.Text(lang.T("泰语界面和泰铢价格显示")).Style(s.FontSize(12), s.TextColor(t.TextMuted))
}
