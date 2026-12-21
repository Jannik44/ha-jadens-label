package main

import (
	"log"
	"net"
	"strings"

	"github.com/grandcat/zeroconf"
)

// announceIPP meldet den Drucker per mDNS/DNS-SD im Netz an (_ipp._tcp mit den
// Untertypen _universal für AirPrint und _print). iPhone, Android, Mac, Windows und
// Linux finden ihn damit von selbst.
func announceIPP(name, host string, port int, uuid, adminURL string) (func(), error) {
	ifaces, ips := lanInterfaces()
	txt := []string{
		"txtvers=1", "qtotal=1", "rp=ipp/print",
		"ty=JADENS 4x6 Labeldrucker", "product=(JADENS 4x6 Labeldrucker)",
		"note=Home Assistant", "priority=50",
		"pdl=application/pdf,image/urf,image/pwg-raster,image/jpeg,image/png",
		"URF=V1.4,CP1,W8,RS300,IS1,MT1",
		"Color=F", "Duplex=F", "Bind=F", "Punch=F", "Sort=F", "Staple=F", "Fax=F", "Scan=F",
		"kind=label", "PaperMax=<legal-A4",
		"UUID=" + uuid, "adminurl=" + adminURL,
	}
	srv, err := zeroconf.RegisterProxy(name, "_ipp._tcp,_universal,_print", "local.", port, host, ips, txt, ifaces)
	if err != nil {
		return nil, err
	}
	log.Printf("mDNS: „%s“ als %s.local (%s) angemeldet", name, host, strings.Join(ips, ", "))
	return srv.Shutdown, nil
}

// lanInterfaces liefert die Netzwerkkarten ins Heimnetz – ohne Docker-/Supervisor-Netze.
func lanInterfaces() ([]net.Interface, []string) {
	all, _ := net.Interfaces()
	var ifs []net.Interface
	var ips []string
	for _, i := range all {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 || i.Flags&net.FlagMulticast == 0 {
			continue
		}
		n := i.Name
		if strings.HasPrefix(n, "docker") || strings.HasPrefix(n, "veth") || strings.HasPrefix(n, "hassio") || strings.HasPrefix(n, "br-") {
			continue
		}
		addrs, _ := i.Addrs()
		var mine []string
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok || ipn.IP.To4() == nil || !ipn.IP.IsGlobalUnicast() {
				continue
			}
			if dockerNet(ipn.IP) {
				continue
			}
			mine = append(mine, ipn.IP.String())
		}
		if len(mine) > 0 {
			ifs = append(ifs, i)
			ips = append(ips, mine...)
		}
	}
	return ifs, ips
}

// dockerNet: Supervisor-Netz 172.30.32.0/23 und Docker-Standardnetz 172.17.0.0/16.
func dockerNet(ip net.IP) bool {
	for _, c := range []string{"172.30.32.0/23", "172.17.0.0/16"} {
		_, n, _ := net.ParseCIDR(c)
		if n.Contains(ip) {
			return true
		}
	}
	return false
}
