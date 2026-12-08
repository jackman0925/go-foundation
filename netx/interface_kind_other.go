//go:build (!linux && !windows && !darwin) || (darwin && !cgo)

package netx

import "net"

func detectInterfaceKind(_ *net.Interface) (InterfaceKind, error) {
	return InterfaceUnknown, nil
}
