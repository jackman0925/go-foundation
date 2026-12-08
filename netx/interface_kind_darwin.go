//go:build darwin && cgo

package netx

/*
#cgo LDFLAGS: -framework CoreFoundation -framework SystemConfiguration
#include <stdlib.h>
#include <SystemConfiguration/SystemConfiguration.h>

// 直接查询系统类型常量，不解析本地化显示名称。
static int foundationInterfaceKind(const char *name) {
	CFStringRef wanted = CFStringCreateWithCString(NULL, name, kCFStringEncodingUTF8);
	if (!wanted) return -1;
	CFArrayRef interfaces = SCNetworkInterfaceCopyAll();
	if (!interfaces) { CFRelease(wanted); return -1; }
	int result = 0;
	for (CFIndex i = 0; i < CFArrayGetCount(interfaces); i++) {
		SCNetworkInterfaceRef iface = (SCNetworkInterfaceRef)CFArrayGetValueAtIndex(interfaces, i);
		CFStringRef bsdName = SCNetworkInterfaceGetBSDName(iface);
		if (!bsdName || !CFEqual(bsdName, wanted)) continue;
		CFStringRef type = SCNetworkInterfaceGetInterfaceType(iface);
		if (type && CFEqual(type, kSCNetworkInterfaceTypeIEEE80211)) result = 2;
		else if (type && CFEqual(type, kSCNetworkInterfaceTypeEthernet)) result = 1;
		break;
	}
	CFRelease(interfaces);
	CFRelease(wanted);
	return result;
}
*/
import "C"

import (
	"fmt"
	"net"
	"unsafe"
)

func detectInterfaceKind(iface *net.Interface) (InterfaceKind, error) {
	name := C.CString(iface.Name)
	defer C.free(unsafe.Pointer(name))
	switch C.foundationInterfaceKind(name) {
	case 1:
		return InterfaceEthernet, nil
	case 2:
		return InterfaceWiFi, nil
	case 0:
		return InterfaceUnknown, nil
	default:
		return InterfaceUnknown, fmt.Errorf("query system network interface types failed")
	}
}
