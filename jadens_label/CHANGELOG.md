# Changelog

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
