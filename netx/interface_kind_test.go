package netx

import (
	"net"
	"testing"
)

func TestDetectInterfaceKindInvalid(t *testing.T) {
	for _, name := range []string{"", "foundation-no-such-interface", "../bad"} {
		kind, err := DetectInterfaceKind(name)
		if kind != InterfaceUnknown || err == nil {
			t.Fatalf("%q: %q %v", name, kind, err)
		}
	}
}

func TestDetectInterfaceKindLocal(t *testing.T) {
	ifaces, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	for _, iface := range ifaces {
		kind, err := DetectInterfaceKind(iface.Name)
		if err != nil {
			if kind != InterfaceUnknown {
				t.Fatalf("%s: %s %v", iface.Name, kind, err)
			}
			t.Logf("%s: platform query unavailable: %v", iface.Name, err)
			continue
		}
		if kind != InterfaceUnknown && kind != InterfaceEthernet && kind != InterfaceWiFi {
			t.Fatal(kind)
		}
		if iface.Flags&net.FlagLoopback != 0 && kind != InterfaceUnknown {
			t.Fatal("classified loopback")
		}
		t.Logf("%s: %s", iface.Name, kind)
	}
}
