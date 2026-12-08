//go:build (!linux && !windows && !darwin) || (darwin && !cgo)

package netx

import (
	"net"
	"testing"
)

func TestInterfaceKindFallback(t *testing.T) {
	kind, err := detectInterfaceKind(&net.Interface{Name: "any"})
	if err != nil || kind != InterfaceUnknown {
		t.Fatalf("%s %v", kind, err)
	}
}
