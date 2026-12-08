package netx

func windowsInterfaceKind(kind uint32, flags uint8) InterfaceKind {
	// HardwareInterface 为最低位，FilterInterface 为次低位。
	// 不沿 vEthernet 等虚拟接口推断其底层有线或无线连接。
	if flags&1 == 0 || flags&2 != 0 {
		return InterfaceUnknown
	}
	switch kind {
	case 6:
		return InterfaceEthernet
	case 71:
		return InterfaceWiFi
	default:
		return InterfaceUnknown
	}
}
