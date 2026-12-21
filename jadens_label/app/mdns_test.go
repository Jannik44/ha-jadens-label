package main

import (
	"testing"

	"github.com/grandcat/zeroconf"
)

// Untertypen müssen als eigene PTR-Namen entstehen – iPhones suchen nach
// _universal._sub._ipp._tcp. Version 1.0.0 von zeroconf hat das nicht gekonnt
// und den ganzen Text als Diensttyp angemeldet.
func TestServiceSubtypes(t *testing.T) {
	e := zeroconf.NewServiceEntry("JADENS", "_ipp._tcp,_universal,_print", "local.")
	if e.Service != "_ipp._tcp" {
		t.Fatalf("Diensttyp %q", e.Service)
	}
	want := map[string]bool{"_universal._sub._ipp._tcp.local.": true, "_print._sub._ipp._tcp.local.": true}
	for _, s := range e.Subtypes {
		delete(want, s)
	}
	if len(want) != 0 {
		t.Errorf("Untertypen fehlen: %v (vorhanden %v)", want, e.Subtypes)
	}
}
