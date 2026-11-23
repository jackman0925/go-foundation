//go:build windows

package pathx

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Windows 的临时目录使用盘符绝对路径。该测试防止将盘符设备映射误判为
// reparse point，导致正常工作目录无法打开。
func TestOpenRootFromDOSVolume(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "report.txt"), []byte("report"), 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := OpenRoot(dir)
	if err != nil {
		t.Fatalf("OpenRoot() error = %v", err)
	}

	rootDir, err := root.OpenDir("")
	if err != nil {
		t.Fatalf("OpenDir(\"\") error = %v", err)
	}
	entries, err := rootDir.ReadDir(-1)
	if closeErr := rootDir.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "report.txt" {
		t.Fatalf("unexpected directory entries: %#v", entries)
	}
	if err := root.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

// Windows 的 NT 状态必须转换为 Go 标准错误，业务层才能保持跨平台分支一致。
func TestWindowsRootMapsFileStatusErrors(t *testing.T) {
	root, err := OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	if _, err := root.Open("missing.txt"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Open(missing.txt) error = %v, want os.ErrNotExist", err)
	}
	file, err := root.OpenFile("existing.txt", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := root.OpenFile("existing.txt", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600); !errors.Is(err, os.ErrExist) {
		t.Fatalf("OpenFile(existing.txt) error = %v, want os.ErrExist", err)
	}
}
