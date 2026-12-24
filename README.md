<div align="center">

# 🏷️ JADENS Label Printer for Home Assistant

**Print shipping labels, PDFs, images and text labels on a JADENS 4×6" thermal printer – over Bluetooth, from Home Assistant and from any device on your network.**

![Version](https://img.shields.io/badge/version-1.3.3-blue)
![Architectures](https://img.shields.io/badge/arch-aarch64%20%7C%20amd64-informational)
![Go](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white)
![Bluetooth SPP](https://img.shields.io/badge/Bluetooth-Classic%20SPP-0082FC?logo=bluetooth&logoColor=white)
![TSPL](https://img.shields.io/badge/protocol-TSPL-orange)
![AirPrint](https://img.shields.io/badge/IPP%20Everywhere-AirPrint-lightgrey?logo=apple)
![MQTT Discovery](https://img.shields.io/badge/MQTT-Discovery-660066?logo=mqtt&logoColor=white)

[![Add repository to Home Assistant](https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg)](https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2FJannik44%2Fha-jadens-label)

</div>

---

## ✨ Features

- **No pairing, no cloud, no app** – talks TSPL straight to the printer's Bluetooth serial port (RFCOMM)
- **Fast over Bluetooth** – bitmaps are sent zlib-compressed: a full 4×6" label takes ~5 s instead of ~27 s
- **Shipping labels just work** – an A4 sheet (GLS, Deutsche Post, …) is cropped to the label, rotated and fitted automatically
- **Scannable codes** – Data Matrix and QR codes are redrawn with whole printer dots after scaling and verified with a decoder before printing (blurry 2.7-dot modules → crisp 3-dot modules)
- **Print from anywhere**
  - the **print dialog** of any phone or computer – IPP Everywhere / AirPrint / Mopria, announced via Bonjour, no drivers (passes the CUPS `ipp-2.0` and `ipp-everywhere` conformance tests)
  - web UI in the Home Assistant sidebar (drag & drop, preview)
  - REST API (`curl -F file=@label.pdf …`)
  - raw port 9100 (PDF, images or TSPL)
  - `notify` entity for automations – text, headings, QR codes and barcodes
- **Print queue** – jobs are accepted instantly and printed in the background
- **Calibrated defaults** – density, speed and offsets tuned on a real JD-668BT

## 📊 Entities

| | Entity | ID | Unit |
|:-:|---|---|:-:|
| 🖨️ | Status (`bereit`, `druckt`, `Papier leer`, `Klappe offen`, …) | `sensor.jadens_label_status` | |
| 📥 | Queue | `sensor.jadens_label_queue` | jobs |
| 🔢 | Labels printed | `sensor.jadens_label_labels_printed` | labels |
| 📄 | Last job *(diagnostic)* | `sensor.jadens_label_last_job` | |
| 📶 | Bluetooth connection *(diagnostic)* | `binary_sensor.jadens_label_connected` | |
| 🔗 | Bluetooth connection setups since start *(diagnostic)* | `sensor.jadens_label_connections` | |
| 🏷️ | Print test label | `button.jadens_label_test_label` | |
| ⏬ | Feed | `button.jadens_label_feed` | |
| 📏 | Calibrate label gap | `button.jadens_label_calibrate` | |
| 🌗 | Print density | `number.jadens_label_density` | |
| ⚡ | Print speed | `number.jadens_label_speed` | |
| ✂️ | Default profile | `select.jadens_label_profile` | |
| 🏁 | Raster mode (auto / black-white / dither) | `select.jadens_label_raster` | |
| ✉️ | Print label (text) | `notify.jadens_label_print` | |

## 🚀 Installation

1. Click the button above **or** add it manually:
   *Settings → Add-ons → Add-on Store → ⋮ → Repositories* →
   enter `https://github.com/Jannik44/ha-jadens-label`
2. Install **JADENS Etikettendrucker** *(built on your HA device the first time – takes a few minutes)*
3. Switch on *Show in sidebar* on the add-on page (Home Assistant leaves it off by default) – the web UI then appears as **Etiketten** in the sidebar
4. Switch on the printer (hold the button for 2 s) and hit **Start** – it is found automatically (name `JD-…`/`JADENS…` or Bluetooth class *printer*; the RFCOMM channel is looked up via SDP), or enter its MAC address
5. Print a **test label** and adjust `offset_x_mm`/`offset_y_mm` until its frame sits 2 mm from every edge. If the label comes out **blank**, your model doesn't understand the compressed bitmap mode – set `compression: none`

> ⚠️ The add-on needs a Bluetooth adapter **with Classic Bluetooth (BR/EDR)** in the Home Assistant host. The printer prints over Classic SPP; ESPHome/Shelly Bluetooth proxies only do BLE and can't be used.

> 💡 With the **Mosquitto broker** add-on and the **MQTT** integration you get all entities incl. buttons and `notify`. Without MQTT there are sensors only.

## 🖨️ Printing

**Print dialog** – the printer shows up as *JADENS Etikettendrucker* on iPhone, Android, Mac, Windows and Linux. Shipping labels printed from an A4 PDF are cropped back out of the shrunk page and enlarged again (at most by the factor the device shrank A4), so they come out the same as an upload. Manual address: `ipp://homeassistant.local:631/ipp/print`. Over **VPN** mDNS doesn't get through – add the printer once by Home Assistant's IP address. On Android the built-in Default Print Service only looks for printers on Wi-Fi – use e.g. the *Samsung Print Service Plugin* or *Mopria Print Service* and add the printer there by IP.

**Web UI** – open *Etiketten* in the sidebar, drop a PDF or image, check the preview, print.

**REST** (from any machine on your network):

```bash
curl -F file=@label.pdf http://homeassistant.local:8099/api/print
curl -F url=https://example.com/label.pdf -F copies=2 http://homeassistant.local:8099/api/print
curl -H 'Content-Type: application/json' -d '{"text":"# Box 12\nScrews M4\nQR: box-12"}' http://homeassistant.local:8099/api/print
```

**Raw port 9100** – `nc homeassistant.local 9100 < label.pdf`, or a raw CUPS queue `socket://homeassistant.local:9100`.

**Automations** – the `notify` entity prints text labels:

```yaml
action: notify.send_message
target:
  entity_id: notify.jadens_label_print
data:
  message: |
    # Werkstatt
    Kiste 12: Schrauben M4
    ---
    QR: https://homeassistant.local:8123
    BC: KISTE-012
```

## ⚙️ Configuration

```yaml
mac: ""                 # empty = find a "JD-…" printer automatically
density: 6              # 0–15, 5–6 is right for the JD-668BT
speed: 3                # 1–6
offset_x_mm: 0          # calibration (negative = left), -1 on the author's JD-668BT
offset_y_mm: 0          # calibration (positive = down), +1 on the author's JD-668BT
label_width_mm: 100
label_height_mm: 150
gap_mm: 2
margin_mm: 3            # free margin when fitting a document
profile: auto           # auto | fit | actual | crop
compression: zlib       # zlib (fast) | none (standard TSPL, for models without zlib)
raster: auto            # auto (dither photos) | threshold (always b/w) | dither (always dither)
# channel: 0            # RFCOMM channel, 0/empty = ask the printer (SDP)
redraw_codes: true      # redraw Data Matrix / QR codes with whole dots
raw9100: true           # network printing on port 9100
ipp: true               # print dialog (IPP Everywhere / AirPrint)
ipp_port: 631
mdns: true              # announce via Bonjour/mDNS
printer_name: JADENS Etikettendrucker
keep_connected: true    # keep the Bluetooth link open (the JD-668BT's BT module dies after ~500 connection setups)
status_interval: 60     # seconds, 0 = only while printing (≥30 min without keep_connected)
debug: false
```

## 🔧 How it works

```
phone / PC / HA ──► print dialog (IPP) · web UI · REST · port 9100 · notify
                          │
                          ▼
              queue ─► renderer (pdftoppm, crop, rotate, fit, redraw codes)
                          │
                          ▼
          TSPL + zlib-compressed BITMAP ─► Bluetooth RFCOMM ─► printer
```

The printer speaks **TSPL** on RFCOMM channel 2 (looked up via SDP – the JD-668BT also has a "WeChat" service on channel 23 that mentions Serial Port only in its profile). Its Bluetooth link only manages ~5 KB/s, so images are sent as `BITMAP x,y,w,h,3,<len>,<zlib data>` – an undocumented compressed mode (bit 1 = black) found by testing; LZO, raw deflate and gzip are parsed but draw nothing. After `PRINT` the printer answers `ENDRECEIVE`; `ESC !?` returns the status byte.

## 🧪 Tested with

| Printer | Firmware name | Result |
|---|---|---|
| JADENS JD-268BT / JD-668BT (4×6", 203 dpi) | `JD-668BT_XXXX` | ✅ all features |

## 📜 License

[PolyForm Noncommercial 1.0.0](LICENSE) – free for private use, commercial use only with permission.
