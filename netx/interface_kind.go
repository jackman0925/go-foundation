package netx

import "net"

// InterfaceKind 表示操作系统报告的网卡连接类型，不代表连接状态或互联网可达性。
type InterfaceKind string

const (
	// InterfaceUnknown 表示类型未确认或平台不支持识别。
	InterfaceUnknown InterfaceKind = "unknown"
	// InterfaceEthernet 表示系统识别的以太网接口。
	InterfaceEthernet InterfaceKind = "ethernet"
	// InterfaceWiFi 表示系统识别的无线局域网接口。
	InterfaceWiFi InterfaceKind = "wifi"
)

// DetectInterfaceKind 查询指定网卡的连接类型，不使用名称猜测，不影响地址筛选。
// 网卡不存在或系统查询失败时返回 unknown 和错误；不支持识别时返回 unknown、nil。
// 结果反映当前系统看到的接口，不追踪虚拟交换机底层链路或虚拟机宿主机硬件。
func DetectInterfaceKind(name string) (InterfaceKind, error) {
	iface, err := net.InterfaceByName(name)
	if err != nil {
		return InterfaceUnknown, err
	}
	if iface.Flags&net.FlagLoopback != 0 {
		return InterfaceUnknown, nil
	}
	return detectInterfaceKind(iface)
}
