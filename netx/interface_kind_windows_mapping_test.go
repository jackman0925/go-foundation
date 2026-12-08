package netx

import "testing"

func TestWindowsInterfaceKind(t *testing.T) {
	for _, tc := range []struct {
		kind  uint32
		flags uint8
		want  InterfaceKind
	}{
		{6, 1, InterfaceEthernet}, {71, 1, InterfaceWiFi},
		{6, 0, InterfaceUnknown}, {71, 0, InterfaceUnknown},
		{6, 3, InterfaceUnknown}, {24, 1, InterfaceUnknown}, {131, 1, InterfaceUnknown},
		{71, 17, InterfaceWiFi},
	} {
		if got := windowsInterfaceKind(tc.kind, tc.flags); got != tc.want {
			t.Fatalf("%+v: %s", tc, got)
		}
	}
}
