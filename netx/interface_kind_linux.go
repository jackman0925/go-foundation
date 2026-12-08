package netx

import (
	"net"
	"path/filepath"
)

func detectInterfaceKind(iface *net.Interface) (InterfaceKind, error) {
	return linuxInterfaceKind(filepath.Join("/sys/class/net", iface.Name))
}
