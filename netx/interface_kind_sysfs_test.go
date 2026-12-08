package netx

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLinuxInterfaceKind(t *testing.T) {
	for _, tc := range []struct {
		name, subsystem, marker, kind string
		device                        bool
		want                          InterfaceKind
	}{
		{"wired", "pci", "", "1", true, InterfaceEthernet},
		{"usb", "usb", "", "1", true, InterfaceEthernet},
		{"wifi", "pci", "wireless", "1", true, InterfaceWiFi},
		{"wifiPhy", "pci", "phy80211", "1", true, InterfaceWiFi},
		{"virtual", "", "", "1", false, InterfaceUnknown},
		{"bluetooth", "bluetooth", "", "1", true, InterfaceUnknown},
		{"other", "pci", "", "772", true, InterfaceUnknown},
		{"missingSubsystem", "", "", "1", true, InterfaceUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.device {
				if err := os.Mkdir(filepath.Join(dir, "device"), 0o755); err != nil {
					t.Fatal(err)
				}
				if tc.subsystem != "" {
					bus := filepath.Join(t.TempDir(), tc.subsystem)
					if err := os.Mkdir(bus, 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink(bus, filepath.Join(dir, "device", "subsystem")); err != nil {
						t.Fatal(err)
					}
				}
			}
			if tc.marker != "" {
				if err := os.Mkdir(filepath.Join(dir, tc.marker), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(dir, "type"), []byte(tc.kind+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			got, err := linuxInterfaceKind(dir)
			if err != nil || got != tc.want {
				t.Fatalf("%s %v", got, err)
			}
		})
	}
}

func TestLinuxInterfaceKindReadErrors(t *testing.T) {
	dir := t.TempDir()
	// 用普通文件作为父路径，稳定产生非“文件不存在”的错误，不依赖运行用户权限。
	file := filepath.Join(dir, "not-directory")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if kind, err := linuxInterfaceKind(file); err == nil || kind != InterfaceUnknown {
		t.Fatalf("%s %v", kind, err)
	}

	if err := os.Mkdir(filepath.Join(dir, "device"), 0o755); err != nil {
		t.Fatal(err)
	}
	bus := filepath.Join(t.TempDir(), "pci")
	if err := os.Mkdir(bus, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(bus, filepath.Join(dir, "device", "subsystem")); err != nil {
		t.Fatal(err)
	}
	if kind, err := linuxInterfaceKind(dir); err == nil || kind != InterfaceUnknown {
		t.Fatalf("missing type: %s %v", kind, err)
	}
}
