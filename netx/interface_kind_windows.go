package netx

import (
	"net"

	"golang.org/x/sys/windows"
)

func detectInterfaceKind(iface *net.Interface) (InterfaceKind, error) {
	row := windows.MibIfRow2{InterfaceIndex: uint32(iface.Index)}
	if err := windows.GetIfEntry2Ex(0, &row); err != nil {
		return InterfaceUnknown, err
	}
	return windowsInterfaceKind(row.Type, row.InterfaceAndOperStatusFlags), nil
}
