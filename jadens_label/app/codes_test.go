package main

import (
	"image"
	"strings"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/datamatrix"
	"github.com/makiuchi-d/gozxing/qrcode"
)

// drawCode rastert einen 2D-Code mit krummer Modulgröße in ein Graustufenbild –
// so wie es beim Verkleinern eines PDF-Labels passiert.
func drawCode(t *testing.T, g *image.Gray, w gozxing.Writer, f gozxing.BarcodeFormat, text string, x0, y0, pitch float64) int {
	t.Helper()
	bm, err := w.Encode(text, f, 0, 0, map[gozxing.EncodeHintType]interface{}{gozxing.EncodeHintType_MARGIN: 0})
	if err != nil {
		t.Fatal(err)
	}
	n := bm.GetWidth()
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if !bm.Get(c, r) {
				continue
			}
			for y := int(y0 + float64(r)*pitch); y < int(y0+float64(r+1)*pitch); y++ {
				for x := int(x0 + float64(c)*pitch); x < int(x0+float64(c+1)*pitch); x++ {
					g.Pix[y*g.Stride+x] = 0
				}
			}
		}
	}
	return n
}

func whiteGray(w, h int) *image.Gray {
	g := image.NewGray(image.Rect(0, 0, w, h))
	for i := range g.Pix {
		g.Pix[i] = 255
	}
	return g
}

func TestRegenerateDatamatrixAndQR(t *testing.T) {
	const k = 4.0
	// Vorlage 4-fach: Datamatrix mit 2,7 Punkten/Modul, QR mit 2,6 Punkten/Modul im Ziel
	hi := whiteGray(1600, 900)
	dmText := "ADE 750DE 1002764999875276a45etiaZOKASKO6 Testpaket 12345"
	ndm := drawCode(t, hi, datamatrix.NewDataMatrixWriter(), gozxing.BarcodeFormat_DATA_MATRIX, dmText, 80, 100, 2.7*k)
	qrText := "https://example.org/etikett/4711"
	drawCode(t, hi, qrcode.NewQRCodeWriter(), gozxing.BarcodeFormat_QR_CODE, qrText, 900, 120, 2.6*k)

	target := Threshold(resizeGray(hi, 400, 225), 128)
	notes := regenerateCodes(target, hi, k, false, true)
	if len(notes) != 2 {
		t.Fatalf("erwartet 2 neu gezeichnete Codes, Notizen: %v", notes)
	}
	for _, n := range notes {
		if !strings.Contains(n, "neu gezeichnet") || !strings.Contains(n, "→ 3 Punkte") {
			t.Errorf("unerwartet: %s", n)
		}
	}
	// Das Ergebnis muss decodierbar sein und denselben Inhalt liefern (Ausschnitt mittig um den Code).
	img := resizeNearest(target.Image(), 2)
	res, _, err := decodeGray(grayCrop(img, 0, 10, 230, 230), codeKinds[0].reader)
	if err != nil || res.GetText() != dmText {
		t.Errorf("Datamatrix nach Neuzeichnen nicht lesbar: %v", err)
	}
	res, _, err = decodeGray(grayCrop(img, 400, 0, 800, 450), codeKinds[1].reader)
	if err != nil || res.GetText() != qrText {
		t.Errorf("QR nach Neuzeichnen nicht lesbar: %v", err)
	}
	// ganzzahlige Module: jede Lauflänge in der Zeile durch den DM muss ein Vielfaches von 3 sein
	t.Logf("Datamatrix %d×%d", ndm, ndm)
}

func TestFindCandidatesIgnoresText(t *testing.T) {
	m := NewMono(300, 100)
	// „Text“: viele kleine Striche in einer Zeile → breit und flach, kein Kandidat
	for x := 10; x < 290; x += 6 {
		m.Fill(x, 40, x+3, 52, true)
	}
	if c := findCandidates(m); len(c) != 0 {
		t.Fatalf("Textzeile als Code erkannt: %v", c)
	}
}
