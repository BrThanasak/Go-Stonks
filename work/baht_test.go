package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"candle/market"
)

func testBahtRates() bahtRates {
	return bahtRates{Rates: map[string]float64{"USD": 1, "THB": 34.2259, "EUR": 0.9}, Updated: time.Now(), USDTUSD: 0.998, USDTUpdated: time.Now()}
}

func TestBahtConversion(t *testing.T) {
	r := testBahtRates()
	now := time.Now()
	for _, tt := range []struct {
		currency    string
		price, want float64
	}{
		{"USD", 137.77, 4715.302243}, {"USDT", 100, 3415.74482}, {"EUR", 90, 3422.59}, {"THB", 100, 100},
	} {
		got, _, _, ok := r.convert(tt.price, tt.currency, now)
		if !ok || math.Abs(got-tt.want) > 1e-6 {
			t.Errorf("%s: %v, %v; want %v", tt.currency, got, ok, tt.want)
		}
	}
	for _, currency := range []string{"", "BTC", "USDC", "XXX"} {
		if _, _, _, ok := r.convert(1, currency, now); ok {
			t.Errorf("invented rate for %q", currency)
		}
	}
	for _, price := range []float64{0, -1, math.Inf(1), math.NaN()} {
		if _, _, _, ok := r.convert(price, "USD", now); ok {
			t.Errorf("accepted price %v", price)
		}
	}
	if _, _, _, ok := r.convert(1, "USD", now.Add(bahtMaxAge+time.Minute)); ok {
		t.Fatal("stale conversion shown")
	}
	r.USDTUpdated = now.Add(-bahtMaxAge - time.Minute)
	if _, _, _, ok := r.convert(1, "USDT", now); ok {
		t.Fatal("stale stablecoin conversion shown")
	}
	if _, _, _, ok := r.convert(1, "USD", now); !ok {
		t.Fatal("USDT failure hid USD conversion")
	}
}

type bahtTransport func(*http.Request) (*http.Response, error)

func (f bahtTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestBahtFetchRetainsRatesOnFailure(t *testing.T) {
	now := time.Now().Unix()
	client := &http.Client{Transport: bahtTransport(func(req *http.Request) (*http.Response, error) {
		body := fmt.Sprintf(`{"result":"success","base_code":"USD","time_last_update_unix":%d,"rates":{"USD":1,"THB":35}}`, now)
		if req.URL.Host == "www.bitstamp.net" {
			body = fmt.Sprintf(`{"last":"0.997","timestamp":"%d"}`, now)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	r := fetchBahtRates(context.Background(), client, bahtRates{})
	got, _, _, ok := r.convert(100, "USDT", time.Now())
	if !ok || math.Abs(got-3489.5) > 1e-6 {
		t.Fatalf("decoded rates: %v %v", got, ok)
	}
	client.Transport = bahtTransport(func(*http.Request) (*http.Response, error) { return nil, errors.New("offline") })
	next := fetchBahtRates(context.Background(), client, r)
	value, _, _, ok := next.convert(100, "USDT", time.Now())
	if !ok || value != got {
		t.Fatalf("transient failure lost last good rate: %v", next)
	}
	client.Transport = bahtTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"result":"error","rates":{"THB":999999}}`))}, nil
	})
	next = fetchBahtRates(context.Background(), client, r)
	value, _, _, ok = next.convert(100, "USDT", time.Now())
	if !ok || value != got {
		t.Fatal("invalid response replaced good rate")
	}
}

func TestBahtDetailsForStocksCryptoAndDollarPair(t *testing.T) {
	for _, tc := range []struct {
		symbol, currency string
		price            float64
		want, doubled    string
	}{
		{"US:NVDA", "", 137.77, "≈ ฿4,715.30 THB", "≈ ฿9,430.60 THB"},
		{"BTCUSDT", "USDT", 100, "≈ ฿3,415.74 THB", "≈ ฿6,831.49 THB"},
		{"ETHUSDT", "USDT", 100, "≈ ฿3,415.74 THB", "≈ ฿6,831.49 THB"},
		{"BITSTAMP:USDTUSD", "USD", 0.998, "≈ ฿34.16 THB", "≈ ฿68.31 THB"},
	} {
		t.Run(tc.symbol, func(t *testing.T) {
			a := testApp()
			a.baht = testBahtRates()
			a.set.Watch = []string{}
			a.set.Chart.WatchDetail = true
			a.set.Chart.WatchW = 280
			a.set.Chart.WatchDetailH = 350
			a.open(tc.symbol, "1h")
			a.loading = false
			a.bars = fakeBars(20, 3600000)
			a.bars[len(a.bars)-1].C = tc.price
			if tc.currency != "" {
				base, _ := a.names(tc.symbol)
				a.infos[tc.symbol] = market.Symbol{Name: tc.symbol, Base: base, Quote: tc.currency, Tick: .0001}
			}
			a.quotes[tc.symbol] = market.Ticker{Symbol: tc.symbol, Last: tc.price, Open: tc.price}
			tt := newTester(a, false)
			if !tt.HasExactText(tc.want) {
				t.Fatalf("missing %q; text %v", tc.want, tt.Texts())
			}
			amount := findBounds(t, tt, tc.want)
			native := findBounds(t, tt, a.commaPrice(tc.symbol, tc.price))
			if amount.Y < native.Y+native.H {
				t.Fatalf("baht amount %v overlaps native price %v", amount, native)
			}
			card := findBounds(t, tt, "拖动调整商品详情的高度")
			if amount.X < card.X || amount.X+amount.W > card.X+card.W+1 {
				t.Fatalf("baht amount %v leaves card %v", amount, card)
			}
			a.bars[len(a.bars)-1].C = 2 * tc.price
			a.quotes[tc.symbol] = market.Ticker{Symbol: tc.symbol, Last: 2 * tc.price, Open: tc.price}
			a.refreshWatch()
			tt.Frame()
			tt.Frame()
			doubled := tc.doubled
			if !tt.HasExactText(doubled) {
				t.Fatalf("price update left old estimate: want %q, text %v", doubled, tt.Texts())
			}
			a.baht.Updated = time.Now().Add(-bahtMaxAge - time.Hour)
			a.publishUI()
			tt.Frame()
			tt.Frame()
			if tt.HasExactText(doubled) || !tt.HasExactText("≈ ฿— THB") {
				t.Fatal("stale conversion remained visible")
			}
		})
	}
}

func TestBahtExtendedPriceAndRateUpdates(t *testing.T) {
	a := yahooApp("US:AAPL", "15m", 900000)
	a.baht = testBahtRates()
	a.set.Chart.WatchDetail = true
	a.set.Chart.WatchW = 280
	a.set.Chart.WatchDetailH = 350
	a.bars[len(a.bars)-1].C = 140
	a.quotes["US:AAPL"] = market.Ticker{Symbol: "US:AAPL", Last: 140, Open: 140}
	a.ext["US:AAPL"] = extState{q: market.ExtQuote{Session: market.SessionPre, Price: 150, Base: 140}, ok: true, asked: time.Now()}
	tt := newTester(a, false)
	if !tt.HasExactText("盘前 ≈ ฿5,133.89 THB") {
		t.Fatalf("missing separate extended estimate: %v", tt.Texts())
	}
	primary := findBounds(t, tt, "≈ ฿4,791.63 THB")
	extended := findBounds(t, tt, "盘前 ≈ ฿5,133.89 THB")
	original := findBounds(t, tt, a.commaPrice("US:AAPL", 150))
	if extended.Y < original.Y+original.H || extended.Y < primary.Y+primary.H {
		t.Fatalf("extended baht %v overlaps prices %v / %v", extended, original, primary)
	}
	a.baht.Rates = map[string]float64{"USD": 1, "THB": 35}
	a.publishUI()
	tt.Frame()
	tt.Frame()
	if !tt.HasExactText("盘前 ≈ ฿5,250.00 THB") {
		t.Fatal("rate refresh did not update extended price")
	}
	a.baht = bahtRates{}
	a.publishUI()
	tt.Frame()
	tt.Frame()
	if !tt.HasExactText("≈ ฿— THB") {
		t.Fatal("missing rate was fabricated")
	}
}

func TestBahtCachedRatesWorkOffline(t *testing.T) {
	a := testApp()
	a.file = filepath.Join(t.TempDir(), "settings.json")
	data, err := json.Marshal(testBahtRates())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(a.file), "baht-rates.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	a.watchBahtRates()
	value, _ := a.bahtEstimate("US:NVDA", 137.77)
	if value != "≈ ฿4,715.30 THB" {
		t.Fatalf("cache did not restore offline conversion: %q", value)
	}
	r := testBahtRates()
	r.Updated = time.Now().Add(-bahtMaxAge - time.Hour)
	data, _ = json.Marshal(r)
	if err := os.WriteFile(filepath.Join(filepath.Dir(a.file), "baht-rates.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	a.watchBahtRates()
	value, _ = a.bahtEstimate("US:NVDA", 137.77)
	if value != "≈ ฿— THB" {
		t.Fatal("stale cache fabricated a current quote")
	}
}

func TestBahtCurrenciesForCurrentWatchlist(t *testing.T) {
	a := testApp()
	for _, symbol := range []string{"NVDA", "TSLA", "CBRS", "NET", "AMZN", "INTC", "CRWV", "SE", "AVGO", "PG", "AMD", "META"} {
		if got := a.bahtCurrency("US:" + symbol); got != "USD" {
			t.Errorf("%s currency=%s", symbol, got)
		}
	}
	for symbol, want := range map[string]string{"BTCUSDT": "USDT", "ETHUSDT": "USDT", "BITSTAMP:USDTUSD": "USD", "CBOE:VIX": "", "FX:USDJPY": "JPY", "HKEX:00700": "HKD"} {
		if got := a.bahtCurrency(symbol); got != want {
			t.Errorf("%s currency=%s want %s", symbol, got, want)
		}
	}
}

func TestBahtRatePopoverAndRetry(t *testing.T) {
	a := testApp()
	a.baht = testBahtRates()
	a.baht.USDTUpdated = time.Now().Add(-73 * time.Hour)
	tt := newTester(a, false)
	click(t, tt, "查看泰铢汇率")
	for _, want := range []string{"1 USD = 34.2259 THB", "1 USDT = 0.998 USD", rateReference(a.baht.USDTUpdated, time.Now()), rateReference(a.baht.Updated, time.Now())} {
		if !tt.HasExactText(want) {
			t.Fatalf("missing rate detail %q", want)
		}
	}
	var jobs []func()
	a.spawn = func(job func()) { jobs = append(jobs, job) }
	click(t, tt, "重试")
	a.refreshBahtRates()
	if len(jobs) != 1 || !tt.HasExactText("正在刷新汇率") {
		t.Fatal("retry did not show a single in-flight check")
	}
	jobs[0]()
	t.Cleanup(a.shutdown)
	tt.Frame()
	tt.Frame()
	if !tt.HasExactText("最近一次未取得有效汇率") || !tt.HasExactText("≈ ฿— THB") || a.bahtTimer == nil {
		t.Fatal("offline retry did not retain expiry and schedule next check")
	}
}

func TestBahtWatchColumn(t *testing.T) {
	a := testApp()
	a.baht = testBahtRates()
	a.set.Chart.WatchW = 520
	a.quotes["ETHUSDT"] = market.Ticker{Symbol: "ETHUSDT", Last: 100}
	tt := newTester(a, false)
	if tt.HasExactText("฿3,415.74") {
		t.Fatal("optional column visible by default")
	}
	click(t, tt, "自选列表的列")
	if err := tt.ChooseMenuItem("≈ THB"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasExactText("฿3,415.74") {
		t.Fatal("watchlist lacks converted row price")
	}
	a.baht.Rates["THB"] *= 2
	a.refreshWatch()
	tt.Frame()
	tt.Frame()
	if !tt.HasExactText("฿6,831.49") {
		t.Fatal("row did not refresh for changed rate")
	}
	a.set.Chart.WatchW = 280
	a.publishUI()
	tt.Frame()
	tt.Frame()
	if tt.HasExactText("฿6,831.49") {
		t.Fatal("column still visible in narrow sidebar")
	}
}

func TestReplayMarketPriceLabel(t *testing.T) {
	a := testApp()
	tt := newTester(a, false)
	if tt.HasExactText("当前市场价格") {
		t.Fatal("replay label visible on live chart")
	}
	a.cutAt(10)
	tt.Frame()
	tt.Frame()
	if !tt.HasExactText("当前市场价格") {
		t.Fatal("missing live price label during replay")
	}
	a.exitReplay()
	tt.Frame()
	tt.Frame()
	if tt.HasExactText("当前市场价格") {
		t.Fatal("replay label remained after exit")
	}
}
