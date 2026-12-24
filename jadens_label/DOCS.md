# JADENS Etikettendrucker

Druckt auf einem JADENS 4×6-Thermodrucker (getestet: JD-268BT, meldet sich als `JD-668BT_XXXX`) per Bluetooth.

Diese Wege gibt es:
- Versandlabels als PDF
- beliebige PDFs und Bilder
- Text-Etiketten mit QR- und Barcodes

Gedruckt wird aus dem **Druckdialog** jedes Handys oder PCs (AirPrint/IPP), aus der Oberfläche in der Seitenleiste, über die REST-API, über Port 9100 oder per `notify` aus Automationen.

## Einrichtung

1. Drucker einschalten. Koppeln ist **nicht** nötig.
2. Add-on starten. Ohne eingetragene MAC sucht es einen Drucker namens „JD-…“ oder „JADENS…“ in Reichweite (ersatzweise ein Gerät mit Bluetooth-Geräteklasse „Drucker“). Den RFCOMM-Kanal erfragt es beim Drucker selbst.
3. Auf der Add-on-Seite **„In der Seitenleiste anzeigen“** einschalten. Home Assistant lässt das bei Add-ons standardmäßig aus. Danach in der Seitenleiste **Etiketten** öffnen und **Testetikett** drücken. Der Rahmen sollte rundum etwa 2 mm vom Rand liegen, sonst den Versatz anpassen (siehe unten). Jeder Drucker sitzt etwas anders: Am JD-668BT des Autors passen −1 mm waagrecht und +1 mm senkrecht.
4. **Kommt das Testetikett leer heraus**, versteht der Drucker den komprimierten Bildmodus nicht. Dann die Option **Bildkompression** auf `none` stellen. Das ist langsamer (~25 s pro Etikett), entspricht aber dem TSPL-Standard.

Voraussetzung: Der Bluetooth-Adapter des HA-Rechners muss **klassisches Bluetooth** (BR/EDR) können. Der Drucker druckt über den seriellen Bluetooth-Port (SPP), nicht über BLE. Bluetooth-Proxys (ESPHome, Shelly) können das nicht.

## Drucken

### Druckdialog (Handy, Tablet, PC)
Das Add-on ist ein ganz normaler Netzwerkdrucker. Er heißt „JADENS Etikettendrucker“ und wird per Bonjour/mDNS im Netz angekündigt.

- **iPhone/iPad:** Teilen → Drucken → Drucker wählen. Es braucht keine App.
- **Android:** Teilen → Drucken → Drucker wählen. Ab Android 8 ist der Standard-Druckdienst eingebaut. Falls der Drucker fehlt: Einstellungen → Verbundene Geräte → Drucken → Standard-Druckdienst einschalten.
- **Mac:** Systemeinstellungen → Drucker → „+“. Er erscheint als AirPrint-Drucker.
- **Windows 10/11:** Einstellungen → Bluetooth & Geräte → Drucker → Gerät hinzufügen. Findet Windows ihn nicht: „Der gewünschte Drucker ist nicht aufgeführt“ → „Drucker über TCP/IP-Adresse oder Hostname hinzufügen“ → Gerätetyp IPP, Adresse `http://<HA-Adresse>:631/ipp/print`.
- **Linux:** Er erscheint automatisch (CUPS, treiberlos). Von Hand geht es so:
  ```bash
  lpadmin -p Etiketten -E -v ipp://<HA-Adresse>:631/ipp/print -m everywhere
  ```

**Über VPN oder aus einem anderen Netz** findet kein Gerät den Drucker von selbst, weil die Ankündigung per mDNS nur im eigenen Netz ankommt. Dann den Drucker einmal mit der IP-Adresse von Home Assistant von Hand hinzufügen. Danach geht das Drucken auch über VPN:

- **Android:** Der eingebaute Standard-Druckdienst sucht Drucker nur im WLAN. Ein von Hand eingetragener Drucker erscheint über mobile Daten mit VPN nicht im Druckdialog, und das Add-on bekommt dabei auch keine einzige Anfrage. Es geht mit einem anderen Druckdienst aus dem Play Store, z. B. **Samsung Print Service Plugin** oder **Mopria Print Service**: im Druckdienst „Drucker hinzufügen“ → IP-Adresse von Home Assistant (z. B. `192.168.0.20`). Danach lässt sich darüber auch über VPN drucken.
- **iPhone/iPad:** iOS kann Drucker nicht von Hand eintragen. Über VPN geht dort nur die Oberfläche in der Home-Assistant-App.
- **Andere Geräte:** Adresse `ipp://<IP-Adresse>:631/ipp/print` wie oben.

Als Papier gibt es 100×150 mm (bzw. die eingestellte Etikettengröße) und 4×6″.

**Versandlabels über den Druckdialog:** Druckt man ein A4-PDF (z. B. GLS) im Druckdialog, verkleinert das Gerät die ganze A4-Seite auf das Etikett, das Label wäre winzig. Das Add-on erkennt, dass der Inhalt nur einen kleinen Teil der Seite füllt. Es schneidet ihn aus und vergrößert ihn wieder, höchstens um so viel, wie das Gerät A4 verkleinert hat. Weil PDFs als Vektoren ankommen, bleibt alles scharf, und die Codes werden wie gewohnt neu gezeichnet.

Für **exakte Originalgröße** (z. B. Internetmarke) ist die Oberfläche oder die REST-API der sicherere Weg. Über den Druckdialog kommt sie nur ungefähr in Originalgröße heraus.

### Oberfläche (Seitenleiste „Etiketten“)
PDF oder Bild hineinziehen. Die Vorschau erscheint sofort, darunter steht, was gemacht wurde, z. B. „Inhalt 198×92 mm ausgeschnitten, Datamatrix 44×44 neu gezeichnet, gedreht, Maßstab 73 %“. Dann **Drucken**. Im Reiter **Text** entstehen Text-Etiketten, im Reiter **URL** wird eine Datei aus dem Netz gedruckt.

### REST-API (Port 8099, aus dem ganzen Netz)

```bash
curl -F file=@label.pdf http://homeassistant.local:8099/api/print
curl -F file=@label.pdf -F profile=fit -F copies=2 http://homeassistant.local:8099/api/print
curl -F file=@logo.png -F raster=dither http://homeassistant.local:8099/api/print
curl -F url=https://beispiel.de/label.pdf http://homeassistant.local:8099/api/print
curl -H 'Content-Type: application/json' -d '{"text":"# Kiste 12\nQR: kiste-12"}' http://homeassistant.local:8099/api/print
curl http://homeassistant.local:8099/api/status
```

`/api/preview` nimmt dasselbe an und liefert die Vorschau als PNG (Base64) statt zu drucken.

### Port 9100
Wie ein klassischer Netzwerkdrucker. PDFs und Bilder werden gerastert, alles andere geht als rohes TSPL unverändert an den Drucker:

```bash
nc homeassistant.local 9100 < label.pdf
```

### Automationen
Die Entität `notify.jadens_label_print` druckt Text-Etiketten:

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

| Zeile | Ergebnis |
|---|---|
| `# Text` | Überschrift (groß, fett) |
| `QR: Inhalt` | QR-Code |
| `BC: Inhalt` | Barcode (Code 128) mit Klartext |
| `---` | Trennlinie |
| sonst | normaler Text, wird umbrochen |

Die Schrift wird automatisch so weit verkleinert, bis alles aufs Etikett passt.

## Profile

| Profil | Wirkung |
|---|---|
| **Automatisch** (`auto`) | Seite im Etikettenformat (100×150 mm oder 4×6″) → ganz drucken. Andere Seiten (z. B. A4-Versandschein) → nur den Inhalt ausschneiden, bei Bedarf verkleinern, höchstens auf 130 % vergrößern. |
| **Ganze Seite einpassen** (`fit`) | ganze Seite, gedreht falls Querformat, verkleinert oder vergrößert |
| **Originalgröße** (`actual`) | 1:1, mittig |
| **Inhalt zuschneiden** (`crop`) | immer nur den Inhalt |

Bilder (PNG, GIF, JPEG) haben keine echte Größe in Millimetern. Sie werden deshalb immer aufs Etikett eingepasst, also auch vergrößert.

Beim Ausschneiden zählt der Block mit der meisten Tinte. Dünne Linien mit Abstand, also Schnittlinien und Falzmarken, werden ignoriert. PDF-Inhalt wird dabei bei Bedarf verkleinert und höchstens auf **130 %** vergrößert, wenn auf dem Etikett Platz ist.

## Schwarz-weiß oder Graustufen

Der Drucker setzt jeden Punkt entweder schwarz oder lässt ihn weiß – echtes Grau gibt es nicht. Grauflächen lassen sich nur als **Punktmuster** (Rastern, Floyd-Steinberg) darstellen.

| Rastermodus | Wirkung | gut für |
|---|---|---|
| **Automatisch** (`auto`, Standard) | Hat mehr als 15 % der Seite Mitteltöne, gilt sie als Foto und wird gerastert (vorher etwas aufgehellt, damit sie nicht zuläuft). Sonst hart schwarz-weiß. | fast alles |
| **Schwarz-weiß** (`threshold`) | Immer harter Schnitt bei mittlerem Grau – Helles wird weiß, Dunkles schwarz | Versandlabels, Text, Codes |
| **Graustufen** (`dither`) | Immer rastern | Logos mit Verläufen, hellgraue Schrift, Screenshots |

Die Entscheidung bei „Automatisch“ fällt pro Seite. Gerasterte Bilder komprimieren schlechter und brauchen per Bluetooth länger (ein Foto ~20 s statt ~5 s).

## 2D-Codes neu zeichnen

Beim Verkleinern fallen die Module eines Datamatrix-Codes auf krumme Punktzahlen, z. B. 2,7 Druckpunkte. Manche Module werden dann 2, andere 3 Punkte breit, und der Code lässt sich kaum scannen. Das Add-on findet deshalb jeden Datamatrix- und QR-Code und tastet ihn in vierfacher Auflösung ab. Dann zeichnet es ihn mit **genau ganzzahligen Punkten pro Modul** neu und prüft das Ergebnis mit einem Decoder. Liefert der neu gezeichnete Code nicht denselben Inhalt, wird das Original gedruckt.

- Ab Originalgröße (≥ 100 %) wird ein Code nie kleiner als im Original, notfalls wird aufgerundet.
- Größer wird ein Code nur, wenn rundherum frei ist.

## Optionen

| Option | Standard | Bedeutung |
|---|---|---|
| `mac` | leer | Bluetooth-Adresse (die klassische, nicht die „_BLE“-Adresse). Leer = automatisch suchen |
| `channel` | leer | RFCOMM-Kanal; leer/0 = beim Drucker erfragen (SDP) |
| `density` | 6 | Druckdichte 0–15. Ab 7 zerlaufen Barcodes |
| `speed` | 3 | Geschwindigkeit 1–6 |
| `offset_x_mm` | 0 | Versatz waagrecht, negativ = nach links (JD-668BT des Autors: −1) |
| `offset_y_mm` | 0 | Versatz senkrecht, positiv = nach unten (JD-668BT des Autors: +1) |
| `label_width_mm` / `label_height_mm` | 100 / 150 | Etikettengröße |
| `gap_mm` | 2 | Abstand zwischen den Etiketten |
| `margin_mm` | 3 | freier Rand beim Einpassen |
| `profile` | auto | Standard-Profil (siehe oben) |
| `raster` | auto | Rastermodus: `auto` = Fotos rastern, sonst schwarz-weiß · `threshold` = immer schwarz-weiß · `dither` = immer rastern |
| `compression` | zlib | Bildkompression; `none` für Drucker ohne zlib-Modus (leere Etiketten) |
| `redraw_codes` | an | 2D-Codes neu zeichnen |
| `raw9100` | an | Druck über Port 9100 |
| `ipp` | an | Druckdialog (IPP/AirPrint) |
| `ipp_port` | 631 | Port des Druckservers |
| `mdns` | an | Drucker per Bonjour/mDNS im Netz bekanntgeben |
| `printer_name` | JADENS Etikettendrucker | Name im Druckdialog |
| `keep_connected` | an | Bluetooth-Verbindung offen halten (empfohlen, siehe „Bekannte Eigenheiten“) |
| `status_interval` | 60 | Statusabfrage in Sekunden, 0 = nur beim Drucken. Ohne gehaltene Verbindung höchstens alle 30 min |
| `mqtt_*` | leer | nur für einen externen MQTT-Broker |
| `debug` | aus | Bluetooth-Verkehr und Details zum Rendern ins Log |

Dichte, Geschwindigkeit und Profil lassen sich auch in Home Assistant ändern; das bleibt über Neustarts erhalten. Ändert man die Option in der Konfiguration, gilt wieder die Option.

## Entitäten

| Entität | ID | Hinweis |
|---|---|---|
| Status | `sensor.jadens_label_status` | bereit, druckt, Klappe offen, Papierstau, Papier leer, Pause, Fehler, nicht erreichbar |
| Warteschlange | `sensor.jadens_label_queue` | offene Aufträge |
| Gedruckte Etiketten | `sensor.jadens_label_labels_printed` | zählt dauerhaft |
| Letzter Auftrag | `sensor.jadens_label_last_job` | Diagnose |
| Bluetooth-Verbindung | `binary_sensor.jadens_label_connected` | Diagnose |
| Bluetooth-Verbindungen | `sensor.jadens_label_connections` | Diagnose: Verbindungsaufbauten seit dem Start |
| Testetikett drucken | `button.jadens_label_test_label` | Rahmen 2 mm vom Rand zum Kalibrieren |
| Vorschub | `button.jadens_label_feed` | ein Etikett weiter |
| Etikettenabstand kalibrieren | `button.jadens_label_calibrate` | misst den Abstand neu (schiebt einige Etiketten durch) |
| Druckdichte / -geschwindigkeit | `number.jadens_label_density` / `_speed` | |
| Standard-Profil | `select.jadens_label_profile` | |
| Rastermodus | `select.jadens_label_raster` | Automatisch / Schwarz-weiß / Graustufen |
| Etikett drucken | `notify.jadens_label_print` | Text-Etiketten |

## Protokollnotizen

Alles am JD-668BT gemessen:
- **Bluetooth:** klassisches SPP, Koppeln nicht nötig. Der Kanal **wechselt**: Der JD-668BT meldete per SDP mal Kanal 1, mal Kanal 2. Deshalb erfragt das Add-on ihn jedes Mal neu per SDP, auch nach Verbindungsfehlern, und man sollte die Option `channel` leer lassen. Dabei zählt die Dienstklasse „Serial Port“, denn der JD-668BT hat einen zweiten Dienst „WeChat“ (Kanal 23), der nur im Profil „Serial Port“ nennt. Der BLE-Teil („…_BLE“) ist mit MTU 23 zu langsam für Bilder.
- **Sprache:** TSPL. `SIZE 100 mm,150 mm`, `GAP 2 mm,0 mm`, `DIRECTION 0` (das Etikett kommt lesbar heraus).
- **Status:** `ESC !?` liefert ein Statusbyte: 0x00 bereit, 0x20 druckt, 0x01 Klappe, 0x02 Stau, 0x04 Papier.
- **Bestätigung:** Nach `PRINT` antwortet der Drucker mit `ENDRECEIVE`.
- **Durchsatz:** Bluetooth schafft nur ~5 KB/s. Unkomprimiert braucht ein volles 4×6-Etikett 120 KB (~27 s). Deshalb wird **komprimiert**: `BITMAP x,y,Breite,Höhe,3,<Länge>,<zlib-Daten>`, ~8 KB, ~5 s. In diesem Modus bedeutet Bit 1 = schwarz. LZO, rohes deflate und gzip werden vom Drucker angenommen, zeichnen aber nichts. Mit `compression: none` wird stattdessen der Standard-Modus 0 gesendet (Bit 1 = weiß).

## Druckserver (IPP)

- **Anforderung:** IPP Everywhere / AirPrint. Die Konformitätsprüfungen von CUPS (`ipp-2.0.test`, `ipp-everywhere.test`) laufen ohne Fehler durch.
- **Operationen:** Print-Job, Validate-Job, Create-Job, Send-Document, Cancel-Job, Cancel-My-Jobs, Get-Job-Attributes, Get-Jobs, Get-Printer-Attributes, Close-Job, Identify-Printer.
- **Formate:** `application/pdf`, `image/urf`, `image/pwg-raster`, `image/jpeg`, `image/png`.
- **Ränder:** Gemeldet wird 1 mm Rand. Bei 0 mm erzeugt CUPS (cups-filters 2.0) einen fehlerhaften Standard-Papiernamen und der Filter stürzt ab.

## Bekannte Eigenheiten

- **Bluetooth-Modul verträgt nur begrenzt viele Verbindungsaufbauten:** Beim JD-668BT ist das Bluetooth zweimal nach rund 500 Verbindungen ausgefallen (488 bzw. 507). Der Drucker lief weiter: grüne Lampe, über USB ansprechbar, Tastendruck schob Etiketten vor. Bluetooth (klassisch und BLE) war aber stumm. Weder Tastendruck noch der TSPL-Reset `ESC !R` brachten es zurück, nur Aus- und Einschalten. Davor gibt es ein paar Minuten, in denen SDP noch antwortet, die Verbindung aber nicht mehr zustande kommt. Deshalb hält das Add-on die Verbindung standardmäßig offen (`keep_connected`).

- **Einschalten:** Den Knopf **2 Sekunden halten**. Ein kurzer Druck lässt den Drucker nur kurz anlaufen, er klickt und geht wieder aus. Nach dem Einstecken des Netzteils bleibt er aus. Ist er aus, meldet das Add-on „nicht erreichbar“, und der nächste Auftrag verbindet nach dem Einschalten automatisch.

- **Abgebrochenes Bild:** Bricht die Verbindung mitten in einem Bild ab, wartet der Drucker auf die restlichen Bytes und reagiert auf nichts mehr. Das Add-on schickt beim nächsten Verbinden Füllbytes und `CLS`, ohne dabei zu drucken.
- **Eine Verbindung:** Der Drucker nimmt nur eine Bluetooth-Verbindung gleichzeitig an. Das Add-on trennt deshalb nach 15 s Leerlauf, damit die Handy-App weiter funktioniert.
- **Statusabfrage:** Bei ausgeschaltetem Drucker steht der Status auf „nicht erreichbar“. Der nächste Auftrag verbindet automatisch neu.
