package main

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"candle/lang"
	"candle/market"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	bahtMaxAge               = 72 * time.Hour
	bahtLineHeight   float32 = 20
	bahtSourceHeight float32 = 16
)

// Rates are USD-base fiat quotes, plus an independently observed USDT/USD price.
type bahtRates struct {
	Rates                  map[string]float64
	Updated                time.Time
	USDTUSD                float64
	USDTUpdated            time.Time
	fiatFailed, usdtFailed bool // last refresh outcome, local to this session
}

func positiveRate(v float64) bool { return v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0) }
func freshBahtRate(at, now time.Time) bool {
	return !at.IsZero() && now.Sub(at) <= bahtMaxAge && at.Sub(now) <= 5*time.Minute
}

func (r bahtRates) convert(price float64, currency string, now time.Time) (float64, float64, time.Time, bool) {
	if !positiveRate(price) {
		return 0, 0, time.Time{}, false
	}
	if currency == "THB" {
		return price, 1, now, true
	}
	if !freshBahtRate(r.Updated, now) || !positiveRate(r.Rates["THB"]) {
		return 0, 0, time.Time{}, false
	}
	rate, at := float64(0), r.Updated
	if currency == "USDT" {
		if !positiveRate(r.USDTUSD) || !freshBahtRate(r.USDTUpdated, now) {
			return 0, 0, time.Time{}, false
		}
		rate = r.Rates["THB"] * r.USDTUSD
		if r.USDTUpdated.Before(at) {
			at = r.USDTUpdated
		}
	} else if positiveRate(r.Rates[currency]) {
		rate = r.Rates["THB"] / r.Rates[currency]
	}
	value := price * rate
	return value, rate, at, positiveRate(value)
}

func (a *application) bahtCurrency(sym string) string {
	if in, ok := market.InstrumentOf(sym); ok {
		if in.Index {
			return ""
		}
		if in.FX && len(in.Code) >= 6 {
			return in.Code[len(in.Code)-3:]
		}
	}
	for _, exchange := range []struct{ prefix, currency string }{
		{"US:", "USD"}, {"CME:", "USD"}, {"SSE:", "CNY"}, {"SZSE:", "CNY"}, {"HKEX:", "HKD"},
		{"KRX:", "KRW"}, {"TSE:", "JPY"}, {"NSE:", "INR"}, {"BSE:", "INR"}, {"BMFBOVESPA:", "BRL"},
	} {
		if strings.HasPrefix(sym, exchange.prefix) {
			return exchange.currency
		}
	}
	if info, ok := a.infos[sym]; ok && info.Quote != "" {
		return info.Quote
	}
	if strings.HasPrefix(sym, "BITSTAMP:") {
		code := strings.TrimSuffix(market.Code(sym), ".P")
		for _, quote := range []string{"USDT", "USDC", "USD", "EUR", "GBP", "BTC", "ETH"} {
			if strings.HasSuffix(code, quote) {
				return quote
			}
		}
		return ""
	}
	_, quote := a.names(sym)
	return quote
}

func (a *application) bahtEstimate(sym string, price float64) (string, string) {
	currency := a.bahtCurrency(sym)
	value, rate, at, ok := a.baht.convert(price, currency, time.Now())
	if !ok {
		return "≈ ฿— THB", lang.T("泰铢估值暂不可用；等待有效汇率")
	}
	hint := lang.F("估算汇率：1 %s ≈ %s THB；截至 %s；来源 ExchangeRate-API https://www.exchangerate-api.com（USDT/USD：Bitstamp）", currency, strconv.FormatFloat(rate, 'f', 6, 64), at.Local().Format("2006-01-02 15:04 MST"))
	return "≈ " + bahtAmount(value, true) + " THB", hint
}

func bahtAmount(value float64, ok bool) string {
	if !ok {
		return "฿—"
	}
	return "฿" + commas(strconv.FormatFloat(value, 'f', 2, 64))
}

func (a *application) bahtLine(t *ui.Theme, prefix, symbol string, price func() float64) {
	type rate struct {
		value   float64
		updated time.Time
		valid   bool
	}
	value := modelValue(a, func() rate {
		v, _, at, ok := a.baht.convert(1, a.bahtCurrency(symbol), time.Now())
		return rate{v, at, ok}
	})
	open := ui.NewSignal(false)
	button := ui.ButtonBase().Key("baht-estimate-"+prefix).
		Style(s.Height(bahtLineHeight), s.Width(s.Fill), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Start), s.Padding(0, 14), s.Cursor(s.CursorPointer)).
		Label(lang.T("查看泰铢汇率")).Tooltip(func() string { value.Get(); _, hint := a.bahtEstimate(symbol, price()); return hint })
	button.Children(func() {
		ui.Text(func() string {
			value.Get()
			text, _ := a.bahtEstimate(symbol, price())
			return prefix + text
		}).Style(s.FontSize(13), s.FontWeight(500), s.FontFeatures("tnum"), s.TextColor(t.Text), s.SingleLine(true))
	}).OnClick(func() { open.Set(!open.Peek()) })
	ui.Popover(button, open, func(panel ui.Element) {
		a.bahtRatePanel(t, symbol, price)
	})
}

func fetchBahtRates(ctx context.Context, client *http.Client, previous bahtRates) bahtRates {
	read := func(url string, out any) bool {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return false
		}
		resp, err := client.Do(req)
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		return resp.StatusCode == http.StatusOK && json.NewDecoder(io.LimitReader(resp.Body, 128<<10)).Decode(out) == nil
	}
	var fx struct {
		Result  string             `json:"result"`
		Base    string             `json:"base_code"`
		Updated int64              `json:"time_last_update_unix"`
		Rates   map[string]float64 `json:"rates"`
	}
	previous.fiatFailed, previous.usdtFailed = true, true
	if read("https://open.er-api.com/v6/latest/USD", &fx) && fx.Result == "success" && fx.Base == "USD" && fx.Rates["USD"] == 1 && positiveRate(fx.Rates["THB"]) && freshBahtRate(time.Unix(fx.Updated, 0), time.Now()) {
		previous.fiatFailed = false
		previous.Rates, previous.Updated = fx.Rates, time.Unix(fx.Updated, 0)
	}
	var usdt struct {
		Last      string `json:"last"`
		Timestamp string `json:"timestamp"`
	}
	if read("https://www.bitstamp.net/api/v2/ticker/usdtusd/", &usdt) {
		value, err := strconv.ParseFloat(usdt.Last, 64)
		ts, tsErr := strconv.ParseInt(usdt.Timestamp, 10, 64)
		if err == nil && tsErr == nil && positiveRate(value) && freshBahtRate(time.Unix(ts, 0), time.Now()) {
			previous.usdtFailed = false
			previous.USDTUSD, previous.USDTUpdated = value, time.Unix(ts, 0)
		}
	}
	return previous
}

func (a *application) watchBahtRates() {
	cache := ""
	if a.file != "" {
		cache = filepath.Join(filepath.Dir(a.file), "baht-rates.json")
		if data, err := os.ReadFile(cache); err == nil {
			_ = json.Unmarshal(data, &a.baht)
		}
	}
	a.refreshBahtRates()
}

// Scheduled and manual checks share one request and one cache writer.
func (a *application) refreshBahtRates() {
	if a.bahtCancel != nil {
		return
	}
	if a.bahtTimer != nil {
		a.bahtTimer.Stop()
		a.bahtTimer = nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	a.bahtCancel = cancel
	previous, client := a.baht, a.bin.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	file := a.file
	a.publishUI()
	a.spawn(func() {
		rates := fetchBahtRates(ctx, client, previous)
		if file != "" && ctx.Err() != context.Canceled {
			dir := filepath.Dir(file)
			if data, err := json.Marshal(rates); err == nil && os.MkdirAll(dir, 0o755) == nil {
				_ = writeAtomic(filepath.Join(dir, "baht-rates.json"), data)
			}
		}
		a.post(func() {
			if ctx.Err() == context.Canceled {
				return
			}
			cancel()
			a.bahtCancel = nil
			a.baht = rates
			a.refreshWatch()
			var timer *time.Timer
			timer = time.AfterFunc(time.Hour, func() {
				a.post(func() {
					if a.bahtTimer == timer {
						a.refreshBahtRates()
					}
				})
			})
			a.bahtTimer = timer
		})
	})
}

// The timestamp belongs to the provider quote, including when it came from disk.
func rateReference(at, now time.Time) string {
	if at.IsZero() {
		return lang.T("尚无汇率数据")
	}
	stamp := at.Local().Format("2006-01-02 15:04 MST")
	if now.Sub(at) > bahtMaxAge {
		return lang.F("已超过72小时 · %s", stamp)
	}
	if !freshBahtRate(at, now) {
		return lang.F("时间戳无效 · %s", stamp)
	}
	return stamp
}

func (a *application) bahtRatePanel(t *ui.Theme, symbol string, price func() float64) {
	type details struct {
		fiat, stable, fiatTime, stableTime, reason string
		fiatFailed, stableFailed, retry, busy      bool
	}
	read := modelValue(a, func() details {
		r, now := a.baht, time.Now()
		cur := a.bahtCurrency(symbol)
		d := details{busy: a.bahtCancel != nil}
		if cur == "" {
			d.reason = lang.T("此品种不支持泰铢估值")
			return d
		}
		if cur == "THB" {
			d.reason = lang.T("原价已是泰铢")
			return d
		}
		d.fiatTime = rateReference(r.Updated, now)
		d.fiatFailed = r.fiatFailed
		format := func(n float64) string {
			if !positiveRate(n) {
				return "—"
			}
			return strconv.FormatFloat(n, 'f', -1, 64)
		}
		d.fiat = "1 USD = " + format(r.Rates["THB"]) + " THB"
		if cur != "USD" && cur != "USDT" && positiveRate(r.Rates[cur]) {
			d.fiat += "\n1 USD = " + format(r.Rates[cur]) + " " + cur
		}
		d.retry = !freshBahtRate(r.Updated, now) || !positiveRate(r.Rates["THB"]) || r.fiatFailed
		if cur == "USDT" {
			d.stable = "1 USDT = " + format(r.USDTUSD) + " USD"
			d.stableTime = rateReference(r.USDTUpdated, now)
			d.stableFailed = r.usdtFailed
			d.retry = d.retry || !freshBahtRate(r.USDTUpdated, now) || !positiveRate(r.USDTUSD) || r.usdtFailed
		} else if !r.Updated.IsZero() && !positiveRate(r.Rates[cur]) {
			d.reason = lang.F("汇率表没有 %s", cur)
		}
		return d
	})
	ui.Column().Style(s.Width(320), s.Padding(12), s.Gap(7)).Children(func() {
		ui.Text(lang.T("泰铢估值依据")).Style(s.FontWeight(600), s.TextColor(t.Text))
		ui.DynamicOn(read.Get, func(d details) {
			source := func(name, rate, stamp string, failed bool) {
				ui.Text(name).Style(s.FontSize(12), s.TextColor(t.TextMuted))
				ui.Text(rate).Style(s.FontSize(14), s.TextColor(t.Text))
				ui.Text(stamp).Style(s.FontSize(12), s.TextColor(t.TextMuted))
				if failed {
					ui.Text(lang.T("最近一次未取得有效汇率")).Style(s.FontSize(12), s.TextColor(t.TextMuted))
				}
			}
			if d.fiat != "" {
				source("ExchangeRate-API", d.fiat, d.fiatTime, d.fiatFailed)
			}
			if d.stable != "" {
				source("Bitstamp", d.stable, d.stableTime, d.stableFailed)
			}
			if d.reason != "" {
				ui.Text(d.reason).Style(s.FontSize(13), s.TextColor(t.Text))
			}
			if d.retry {
				label := lang.T("重试")
				if d.busy {
					label = lang.T("正在刷新汇率")
				}
				ui.Button(label).Disabled(d.busy).OnClick(a.refreshBahtRates)
			}
		})
		ui.Show(func() bool { return !positiveRate(price()) }, func() { ui.Text(lang.T("尚无有效市价")) })
	})
}
