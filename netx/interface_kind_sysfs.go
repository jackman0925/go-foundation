package netx

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

func linuxInterfaceKind(dir string) (InterfaceKind, error) {
	// 无设备关联的 bridge、veth、tun 等不能因 ARPHRD_ETHER 被当作有线连接。
	device := filepath.Join(dir, "device")
	if _, err := os.Stat(device); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return InterfaceUnknown, nil
		}
		return InterfaceUnknown, err
	}
	for _, marker := range []string{"wireless", "phy80211"} {
		if _, err := os.Stat(filepath.Join(dir, marker)); err == nil {
			return InterfaceWiFi, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return InterfaceUnknown, err
		}
	}
	// Bluetooth PAN 也可能呈现以太网帧，不能将其当作有线网卡。
	subsystem, err := filepath.EvalSymlinks(filepath.Join(device, "subsystem"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return InterfaceUnknown, nil
		}
		return InterfaceUnknown, err
	}
	switch filepath.Base(subsystem) {
	case "pci", "usb", "platform":
	default:
		return InterfaceUnknown, nil
	}
	data, err := os.ReadFile(filepath.Join(dir, "type"))
	if err != nil {
		return InterfaceUnknown, err
	}
	if strings.TrimSpace(string(data)) == "1" {
		return InterfaceEthernet, nil
	}
	return InterfaceUnknown, nil
}
