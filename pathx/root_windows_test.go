//go:build windows

package pathx

import "testing"

// Windows 的临时目录使用盘符绝对路径。该测试防止将盘符设备映射误判为
// reparse point，导致正常工作目录无法打开。
func TestOpenRootFromDOSVolume(t *testing.T) {
	root, err := OpenRoot(t.TempDir())
	if err != nil {
		t.Fatalf("OpenRoot() error = %v", err)
	}
	if err := root.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}
