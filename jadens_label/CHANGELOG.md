# Changelog

## 1.3.3

- **Druckdialog-Anfragen im Log:** Jede IPP-Anfrage eines Geräts steht jetzt im Log, mit Adresse, Vorgang (z. B. `Get-Printer-Attributes`, `Print-Job`), Ergebnis, Größe, Dauer und Programm. Fehler stehen immer drin. Erfolgreiche Wiederholungen erscheinen je Gerät und Vorgang höchstens alle 10 Minuten, mit `debug` jede. Damit lässt sich nachvollziehen, warum ein Gerät den Drucker als „nicht verfügbar“ anzeigt.

## 1.3.2

- **Drucker wird im Netz zuverlässig gefunden:** Die Ankündigung im Netz (mDNS/Bonjour) hat jetzt eine eigene, kleine Umsetzung statt der Bibliothek `zeroconf`. Mit der Bibliothek blieben drei Arten von Nachfragen unbeantwortet:
  - Adresse und Port eines Druckernamens mit Leerzeichen, also auch von „JADENS Etikettendrucker“
  - der AirPrint-Untertyp `_universal`, nach dem iPhones und Macs suchen
  - der Hostname `jadens-label.local`

  Geräte, die sich alles aus der ersten Antwort holen (z. B. viele Android-Handys), fanden den Drucker trotzdem. Andere (Linux/Avahi, iPhone, Mac) oft nicht.
- **Doku – Drucken über VPN:** Über VPN kommt die Ankündigung grundsätzlich nicht an. Den Drucker dann einmal mit der IP-Adresse von Home Assistant hinzufügen. Die Anleitung für Android steht in der Doku.

## 1.3.1

- **Textfeld leer:** Im Reiter „Text“ der Oberfläche ist das Feld nicht mehr mit einem Beispiel vorausgefüllt. Das Beispiel steht nur noch als grauer Platzhalter da und muss vor dem eigenen Text nicht erst gelöscht werden.

## 1.3.0

- **Rastermodus wählbar:** Der Drucker kennt nur Schwarz und Weiß. Graues lässt sich nur als Punktmuster (Rastern) darstellen.
  - **Automatisch** (Standard, wie bisher): Fotos werden gerastert, alles andere hart schwarz-weiß.
  - **Schwarz-weiß:** immer hart, für Labels mit Codes. Graues verschwindet oder wird schwarz.
  - **Graustufen:** immer rastern, z. B. für Logos mit Verläufen oder hellgraue Schrift.
- **Wo einstellbar:**
  - Option `raster` als Standard
  - Entität `select.jadens_label_raster` in HA
  - Auswahl „Raster“ in der Oberfläche pro Druck
  - Parameter `raster` in der REST-API (`auto`, `threshold`, `dither`)
  - Der Druckdialog am Handy nutzt den Standard.

## 1.2.0

- **Bluetooth stürzt nicht mehr nach einigen Stunden ab:** Zweimal hat sich das Bluetooth des Druckers nach rund **500 Verbindungsaufbauten** verabschiedet (488 bzw. 507). Der Drucker lief weiter (grüne Lampe, über USB ansprechbar), nur Aus- und Einschalten brachte das Bluetooth zurück. Ursache war das bisherige Vorgehen des Add-ons: jede Minute verbinden, Status abfragen, nach 15 s trennen, also 1440 Verbindungen pro Tag.
- **Neue Option „Bluetooth-Verbindung halten“ (`keep_connected`, Standard an):** Die Verbindung bleibt offen, der Status wird darüber abgefragt. Neu verbunden wird nur, wenn sie abreißt.
- **Rückfall:** Ist die Option aus, wird der Status höchstens alle 30 Minuten abgefragt.
- **Neuer Diagnose-Sensor „Bluetooth-Verbindungen“** (`sensor.jadens_label_connections`): zählt die Verbindungsaufbauten seit dem Start. Mit gehaltener Verbindung sollte er kaum wachsen.

## 1.1.7

- **Kleine Labels etwas größer:** Im Profil „Automatisch“ werden ausgeschnittene PDF-Labels jetzt bis **130 %** vergrößert, wenn auf dem Etikett Platz ist. Vorher galt höchstens 100 %. Ein Einschreiben (96×54 mm) kommt so mit 130 % heraus, GLS-Labels werden wie bisher verkleinert.
- **Fehler behoben – verkleinerte Codes:** Wurde ein Code beim Neuzeichnen kleiner als vorher (z. B. 4,4 → 4 Punkte pro Modul), blieben Reste des alten Codes als Rand stehen. Die Ruhezone war damit kaputt, und Scanner fanden den Code nicht. Jetzt wird die alte Fläche mit gelöscht. Die Gegenprobe prüft den Code zusätzlich im fertigen Etikett mit seiner Umgebung.
- **Codemodule nur bei Bedarf aufgerundet:** Aufgerundet wird nur noch, wenn ein Code sonst kleiner als im Original würde.

## 1.1.6

- **Kleine Bilder werden vergrößert:** PNG, GIF und JPEG haben keine echte Größe in Millimetern. Bisher galt dafür „höchstens 100 %“, also ein Bildpunkt pro Druckpunkt, und ein Handybild mit 388×498 Bildpunkten kam nur 48×62 mm groß heraus. Jetzt werden solche Bilder aufs Etikett eingepasst. PDFs bleiben bei „höchstens 100 %“, damit Frankierungen in Originalgröße gedruckt werden.
- **Doku:** Hinweis auf „In der Seitenleiste anzeigen“ und auf das Einschalten des Druckers (Knopf 2 s halten).

## 1.1.5

- **Hängende Bluetooth-Verbindung lösen:** Ist der Drucker per Funk da, die Verbindung kommt aber nicht zustande, fragt das Add-on BlueZ nach dem Zustand und schreibt ihn ins Log. Meldet BlueZ eine noch offene Verbindung, wird sie getrennt, damit der nächste Versuch frisch verbindet (höchstens alle 5 Minuten).

## 1.1.4

- **Verbindung trotz Unterbrechungen:** Die Kanalsuche brach gelegentlich mit „interrupted system call“ ab. Signale der Go-Laufzeit unterbrachen den Verbindungsaufbau, und das Add-on riet dann Kanal 2. Verbindungsaufbau, Lesen und Schreiben warten Unterbrechungen jetzt ab.
- **„Aus“ und „keine Verbindung“ getrennt:** Meldet sich der Drucker per Funk gar nicht („host is down“), heißt es „ausgeschaltet?“. Ist er per Funk da, aber die Verbindung kommt nicht zustande („connection timed out“), steht das jetzt so im Log. 1.1.3 hatte beides als „ausgeschaltet“ gemeldet.

## 1.1.3

- **Ausgeschalteter Drucker wird erkannt:** Das Log meldet jetzt klar „Drucker antwortet nicht – ausgeschaltet? Zum Einschalten den Knopf 2 Sekunden halten“ statt „operation now in progress“ oder „host is down“. Dazu steht dort, wie lange der letzte Druck her ist.
- **Kanal nach Zeitüberschreitung neu erfragen:** Nach einem Verbindungsversuch ins Leere blieb das Add-on bisher beim geratenen Kanal 2 hängen. Hatte der Drucker nach dem Einschalten Kanal 1, wurde er nicht mehr gefunden.
- **Kein unnötiger zweiter Versuch:** Bei ausgeschaltetem Drucker wartet ein Auftrag nicht mehr doppelt.

## 1.1.2

- **Fotos aus dem Druckdialog werden gerastert:** Handys schicken Bilder als PDF. Dort gab es bisher nur einen harten Schwellwert, ein Foto wurde zu einer fast schwarzen Fläche. Jetzt erkennt das Add-on Fotos auch im PDF und rastert sie (Floyd-Steinberg).
- **Fotos etwas heller:** Thermodrucker drucken Punkte breiter, als sie sind. Fotos werden deshalb vor dem Rastern aufgehellt, damit sie nicht zulaufen.
- **Status „druckt“:** Während eines Auftrags zeigt `sensor.jadens_label_status` jetzt „druckt“. Bisher sprang er direkt von „bereit“ auf „bereit“, weil der Drucker während eines Auftrags nicht abgefragt wird.

## 1.1.1

- **iPhones finden den Drucker:** Die mDNS-Ankündigung enthielt den Diensttyp falsch (`_ipp._tcp,_universal,_print` als ein Name). Damit fehlte der AirPrint-Untertyp `_universal`, nach dem iPhones suchen. Jetzt wird er korrekt angemeldet.
- **Wechselnder Bluetooth-Kanal:** Der JD-668BT meldet seinen seriellen Kanal mal als 1, mal als 2. Nach einem Verbindungsfehler wird der Kanal deshalb neu erfragt, statt beim alten zu bleiben. Ein von Hand eingestellter Kanal bleibt unverändert.

## 1.1.0

**Drucken aus dem Druckdialog** – von iPhone, Android, Mac, Windows und Linux, ohne Treiber oder App.

- **Netzwerkdrucker:** Das Add-on ist jetzt ein IPP-Everywhere/AirPrint-Drucker. Es meldet sich per mDNS/Bonjour im Netz an, Geräte finden es unter dem Namen „JADENS Etikettendrucker“.
- **Formate:** PDF, Apple Raster (iPhone/Mac), PWG Raster (Windows/Android/Linux), JPEG und PNG.
- **Versandlabels aus dem Druckdialog:** Druckt man ein A4-PDF über den Druckdialog, verkleinert das Gerät die ganze Seite auf das Etikett. Das Add-on erkennt das, schneidet das Label wieder aus und macht die Verkleinerung rückgängig. Codes werden wie gewohnt neu gezeichnet. Frankierungen (Internetmarke) kommen so etwa in Originalgröße heraus.
- **Konformität:** besteht die Prüfungen von CUPS für IPP 2.0 und IPP Everywhere (`ipptool ipp-2.0.test`, `ipp-everywhere.test`).
- **Diagnose:** Das Log zeigt alle Bluetooth-Dienste des Druckers (SDP) mit Kanal.

## 1.0.1

Damit das Add-on auch mit anderen JADENS-Druckern und ohne Handarbeit läuft:

- **Kanal wird beim Drucker erfragt (SDP).** Es ist nicht mehr fest Kanal 2. Andere Modelle oder Firmwares können einen anderen Kanal nutzen. Der zusätzliche „WeChat“-Dienst des JD-668BT wird dabei richtig übergangen.
- **Neue Option „Bildkompression“ (`zlib`/`none`).** Kommen bei einem anderen Modell leere Etiketten heraus, druckt `none` unkomprimiert. Das ist langsamer, entspricht aber dem TSPL-Standard.
- **Breitere Druckersuche:** Namen „JD-…“ oder „JADENS…“, ersatzweise jedes Gerät mit Bluetooth-Geräteklasse Drucker und serieller Schnittstelle.
- **Versatz standardmäßig 0/0.** Die bisherigen −1/+1 mm galten nur für den Drucker des Autors. Bestehende Einstellungen bleiben erhalten.

## 1.0.0

Erste Version.

- **Drucken per Bluetooth** auf dem JADENS 4×6-Thermodrucker, ohne Koppeln und ohne App.
- **Komprimierte Bilder:** Ein volles Etikett ist nach ~5 s statt ~27 s durch, weil die Bluetooth-Verbindung des Druckers nur ~5 KB/s schafft.
- **Versandlabels automatisch passend:** Ein A4-Versandschein (GLS, Deutsche Post …) wird auf das Label zugeschnitten, gedreht und eingepasst.
- **Scanbare Codes:** Datamatrix- und QR-Codes werden nach dem Verkleinern mit ganzen Druckpunkten neu gezeichnet und gegengeprüft. Vorher waren GLS-Codes kaum scanbar.
- **Druckwege:**
  - Oberfläche in der Seitenleiste mit Vorschau
  - REST-API
  - Port 9100
  - `notify` für Text-Etiketten mit QR- und Barcodes
- **Entitäten in Home Assistant:** Status, Warteschlange, Zähler, Testetikett, Vorschub, Kalibrieren, Dichte, Geschwindigkeit, Profil.
- **Standardwerte** am echten Drucker ermittelt: Dichte 6, Versatz 1 mm links und 1 mm nach unten.
