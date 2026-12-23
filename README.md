<div align="center">

<img src="work/assets/icon.png" width="104" height="104" alt="Go Stonks icon">

# Go Stonks 📈

*Buy High. Sell Low. Repeat.*

**by UNKNOWS**

Native desktop charts for macOS, Windows and Linux. Read the chart in its original currency and check the estimated value in Thai baht alongside it.

**English** · [ภาษาไทย](#ภาษาไทย) · [Download](#download) · [First chart](#first-chart) · [Build](#build-from-source) · [MIT](LICENSE)

<img src="docs/screenshots/en.gif" width="100%" alt="Recording of Go Stonks in dark mode: Bar Replay plays an hourly BTC/USDT chart forward with moving averages, volume and MACD, beside a watchlist with a THB column">

*Recorded in the app on macOS: Bar Replay over past Binance prices. [See Thai in light mode](#ภาษาไทย).*

</div>

## Download

[Go Stonks 0.20.1 · Preview 2](https://github.com/BrThanasak/Go-Stonks/releases/tag/v0.20.1-preview.2) · [SHA-256 checksums](https://github.com/BrThanasak/Go-Stonks/releases/download/v0.20.1-preview.2/SHA256SUMS.txt)

Sign in to GitHub with access to this private repository. Choose the package for your processor.

| Platform | Download | After extracting |
| --- | --- | --- |
| macOS · Apple Silicon | [Apple Silicon ZIP](https://github.com/BrThanasak/Go-Stonks/releases/download/v0.20.1-preview.2/Go-Stonks-0.20.1-macOS-AppleSilicon.zip) | Move `Go Stonks.app` to Applications. |
| macOS · Intel | [Intel ZIP](https://github.com/BrThanasak/Go-Stonks/releases/download/v0.20.1-preview.2/Go-Stonks-0.20.1-macOS-Intel.zip) | Move `Go Stonks.app` to Applications. |
| Windows · x64 | [Windows ZIP](https://github.com/BrThanasak/Go-Stonks/releases/download/v0.20.1-preview.2/Go-Stonks-0.20.1-Windows-x64.zip) | Open `Go-Stonks\Go Stonks.exe`. |
| Linux · x64 | [Linux tar.gz](https://github.com/BrThanasak/Go-Stonks/releases/download/v0.20.1-preview.2/Go-Stonks-0.20.1-Linux-x64.tar.gz) | Run `./Go-Stonks/go-stonks`. Requires glibc and GTK 4.14+. |

The Intel Mac build was tested on a desktop. The other three packages were cross-compiled and checked as archives. They still need on-device testing. The Mac apps use ad hoc signatures and lack Apple notarization. The Windows executable is unsigned.

**Manual updates.** Go Stonks does not check GitHub for updates. To upgrade, quit the app, download a build from [Releases](https://github.com/BrThanasak/Go-Stonks/releases), and replace the previous app or extracted folder.

**Upgrading from OpenBar?** Quit OpenBar first. Go Stonks reuses the same settings, drawings, watchlists and sync files on this machine. Keep the existing data folder in place.

## First chart

1. Open **Settings → Appearance → Language** and choose **English**, **ไทย** or **System**. English is the fallback.
2. Click the symbol at the top left, search for `BTCUSDT`, and select a market. Choose **1h** for hourly candles.
3. Open **Watchlist columns** and enable **≈ THB**. Widen the watchlist if the column is hidden. The selected symbol also shows a baht estimate below its price.
4. Open **Indicators** to add a moving average or MACD. Drag the chart to pan and scroll to zoom.

### How the baht estimate works

The chart keeps the market's quote currency. For a USDT pair, Go Stonks multiplies the last price by the USDT/USD rate from Bitstamp and the USD/THB rate from ExchangeRate-API. Rates refresh about once an hour. A missing, unsupported or expired rate (over 72 hours old) leaves the estimate unavailable. Open the rate details to see the source and timestamp.

## Charting tools

| Task | Tools |
| --- | --- |
| Follow markets | Watchlists, price alerts and symbol search across crypto, equities, indices, futures and forex. Feed availability, delays and account requirements vary by provider. |
| Compare charts | Multiple panes, timeframes, drawing tools, volume and technical indicators. |
| Test an idea | Bar replay, paper trading and backtesting for a subset of Pine Script. Check script compatibility before relying on results. |
| Review data | Export chart data to CSV. Keep private exports and account credentials outside this repository. |

## Build from source

Use Go 1.27.3. The module in [work](work/) pins [MyGo](https://github.com/egoist/mygo) to `v1.0.0-beta.11`. The first run needs network access to download dependencies.

```sh
cd work
go test -count=1 ./...
go vet ./...
go run .
```

To package all four targets on a Mac with Xcode Command Line Tools, run the following from the repository root.

```sh
./build-desktop.command
```

The script prints the path to a new packages folder containing four archives and `SHA256SUMS.txt`. From that folder, run `shasum -a 256 -c SHA256SUMS.txt` to verify them. Packaging leaves the installed app untouched and does not upload files.

[Build guide in Thai](BUILD-TH.md) · [Changelog](CHANGELOG.md)

## ภาษาไทย

Go Stonks ใช้ดูกราฟหุ้น คริปโต และตลาดอื่น ๆ บน macOS, Windows และ Linux ดูราคาตามสกุลเงินเดิมของตลาด พร้อมเทียบเป็นเงินบาทได้ในหน้าจอเดียว

![กราฟ BTC/USDT ในโหมดสว่างพร้อมเมนูภาษาไทยและคอลัมน์ราคาเงินบาทในรายการโปรด](docs/screenshots/th.png)

[ดาวน์โหลดไฟล์ให้ตรงกับเครื่อง](#download) แล้วแตกไฟล์ เปิดแอปและไปที่ **Settings → Appearance → Language → ไทย**

ถ้าอยากดูราคาเป็นบาทหลายตัวพร้อมกัน ให้เปิด **คอลัมน์รายการโปรด** แล้วเลือก **≈ THB** ราคาเงินบาทเป็นค่าประมาณ ตัวเลขในภาพเป็นข้อมูลจำลอง

[อ่านคู่มือภาษาไทยฉบับเต็ม](README.th.md)

## Credits and license

Go Stonks customizations © 2026 UNKNOWS. Based on [OpenBar](https://github.com/margbug01/OpenBar) by margbug01. See the [MIT license](LICENSE) and [third-party notices](licenses/README.txt).
