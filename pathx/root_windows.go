//go:build windows

package pathx

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

type windowsRoot struct{ handle windows.Handle }

// Windows 使用 NtCreateFile 的 RootDirectory 约束每一段路径，OBJ_DONT_REPARSE
// 会使 junction、符号链接等 reparse point 在解析前被拒绝。
func openRoot(path string) (rootHandle, error) {
	if path == "" {
		return nil, ErrInvalidPath
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	// 盘符路径会先经过 Windows 的 \??\C: 设备映射；该映射本身是对象管理器
	// 的符号链接，不能将 OBJ_DONT_REPARSE 直接用于完整绝对路径。
	handle, relativePath, err := openVolumeRoot(abs)
	if err != nil {
		return nil, secureWindowsError(err)
	}
	if relativePath == "." {
		return &windowsRoot{handle: handle}, nil
	}
	parts, err := rootParts(filepath.ToSlash(relativePath))
	if err != nil {
		windows.CloseHandle(handle)
		return nil, err
	}
	for _, part := range parts {
		next, err := ntOpen(handle, part, windows.FILE_GENERIC_READ|windows.FILE_TRAVERSE, windows.FILE_OPEN, windows.FILE_DIRECTORY_FILE)
		if err != nil {
			windows.CloseHandle(handle)
			return nil, secureWindowsError(err)
		}
		if err := windows.CloseHandle(handle); err != nil {
			windows.CloseHandle(next)
			return nil, err
		}
		handle = next
	}
	return &windowsRoot{handle: handle}, nil
}

// openVolumeRoot 打开由 Windows 管理的卷根。卷根以下的每一级目录都必须由
// ntOpen 以 OBJ_DONT_REPARSE 打开，确保用户配置的工作目录不会经过 reparse point。
func openVolumeRoot(abs string) (windows.Handle, string, error) {
	volume := filepath.VolumeName(abs)
	if volume == "" {
		return 0, "", ErrInvalidPath
	}
	volumeRoot := volume + `\`
	relativePath, err := filepath.Rel(volumeRoot, abs)
	if err != nil {
		return 0, "", err
	}
	name, err := windows.UTF16PtrFromString(volumeRoot)
	if err != nil {
		return 0, "", err
	}
	handle, err := windows.CreateFile(
		name,
		windows.FILE_GENERIC_READ|windows.FILE_TRAVERSE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS,
		0,
	)
	if err != nil {
		return 0, "", err
	}
	return handle, relativePath, nil
}

func (r *windowsRoot) close() error { return windows.CloseHandle(r.handle) }

func (r *windowsRoot) openDir(name string) (*os.File, error) {
	if name == "" || name == "." {
		// 单独打开根目录，避免 DuplicateHandle 共享目录枚举状态。NT API 中
		// RootDirectory 下的 "." 不是合法对象名，空相对名称才表示根目录本身。
		handle, err := ntOpen(r.handle, "", windows.FILE_GENERIC_READ|windows.FILE_TRAVERSE, windows.FILE_OPEN, windows.FILE_DIRECTORY_FILE)
		if err != nil {
			return nil, secureWindowsError(err)
		}
		return os.NewFile(uintptr(handle), "."), nil
	}
	current, err := r.duplicate()
	if err != nil {
		return nil, err
	}
	parts, err := rootParts(name)
	if err != nil {
		windows.CloseHandle(current)
		return nil, err
	}
	for _, part := range parts {
		next, err := ntOpen(current, part, windows.FILE_GENERIC_READ|windows.FILE_TRAVERSE, windows.FILE_OPEN, windows.FILE_DIRECTORY_FILE)
		if err != nil {
			windows.CloseHandle(current)
			return nil, secureWindowsError(err)
		}
		if err := windows.CloseHandle(current); err != nil {
			windows.CloseHandle(next)
			return nil, err
		}
		current = next
	}
	return os.NewFile(uintptr(current), parts[len(parts)-1]), nil
}

func (r *windowsRoot) openFile(name string, flag int, perm fs.FileMode) (*os.File, error) {
	parent, base, err := r.parent(name)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(parent)
	handle, err := ntOpen(parent, base, windowsAccess(flag), windowsDisposition(flag), 0)
	if err != nil {
		return nil, secureWindowsError(err)
	}
	return os.NewFile(uintptr(handle), base), nil
}

func (r *windowsRoot) mkdirAll(name string, perm fs.FileMode) error {
	parts, err := rootParts(name)
	if err != nil {
		return err
	}
	current, err := r.duplicate()
	if err != nil {
		return err
	}
	defer windows.CloseHandle(current)
	for _, part := range parts {
		next, err := ntOpen(current, part, windows.FILE_GENERIC_READ|windows.FILE_TRAVERSE, windows.FILE_OPEN_IF, windows.FILE_DIRECTORY_FILE)
		if err != nil {
			return secureWindowsError(err)
		}
		if err := windows.CloseHandle(current); err != nil {
			windows.CloseHandle(next)
			return err
		}
		current = next
	}
	return nil
}

func (r *windowsRoot) remove(name string) error {
	parent, base, err := r.parent(name)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(parent)
	handle, err := ntOpen(parent, base, windows.DELETE|windows.SYNCHRONIZE, windows.FILE_OPEN, 0)
	if err != nil {
		return secureWindowsError(err)
	}
	defer windows.CloseHandle(handle)
	var iosb windows.IO_STATUS_BLOCK
	deleteFile := byte(1)
	if err := windows.NtSetInformationFile(handle, &iosb, &deleteFile, 1, windows.FileDispositionInformation); err != nil {
		return secureWindowsError(err)
	}
	return nil
}

func (r *windowsRoot) rename(oldName, newName string) error {
	oldParent, oldBase, err := r.parent(oldName)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(oldParent)
	newParent, newBase, err := r.parent(newName)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(newParent)
	source, err := ntOpen(oldParent, oldBase, windows.DELETE|windows.SYNCHRONIZE, windows.FILE_OPEN, 0)
	if err != nil {
		return secureWindowsError(err)
	}
	defer windows.CloseHandle(source)
	return renameHandle(source, newParent, newBase)
}

func (r *windowsRoot) parent(name string) (windows.Handle, string, error) {
	parts, err := rootParts(name)
	if err != nil {
		return 0, "", err
	}
	current, err := r.duplicate()
	if err != nil {
		return 0, "", err
	}
	for _, part := range parts[:len(parts)-1] {
		next, err := ntOpen(current, part, windows.FILE_GENERIC_READ|windows.FILE_TRAVERSE, windows.FILE_OPEN, windows.FILE_DIRECTORY_FILE)
		if err != nil {
			windows.CloseHandle(current)
			return 0, "", secureWindowsError(err)
		}
		if err := windows.CloseHandle(current); err != nil {
			windows.CloseHandle(next)
			return 0, "", err
		}
		current = next
	}
	return current, parts[len(parts)-1], nil
}

func (r *windowsRoot) duplicate() (windows.Handle, error) {
	var duplicate windows.Handle
	process := windows.CurrentProcess()
	if err := windows.DuplicateHandle(process, r.handle, process, &duplicate, 0, false, windows.DUPLICATE_SAME_ACCESS); err != nil {
		return 0, err
	}
	return duplicate, nil
}

func ntOpen(parent windows.Handle, name string, access uint32, disposition uint32, options uint32) (windows.Handle, error) {
	objectName, err := windows.NewNTUnicodeString(name)
	if err != nil {
		return 0, err
	}
	oa := &windows.OBJECT_ATTRIBUTES{
		Length:        uint32(unsafe.Sizeof(windows.OBJECT_ATTRIBUTES{})),
		RootDirectory: parent,
		ObjectName:    objectName,
		Attributes:    windows.OBJ_CASE_INSENSITIVE | windows.OBJ_DONT_REPARSE,
	}
	var handle windows.Handle
	var iosb windows.IO_STATUS_BLOCK
	var allocation int64
	err = windows.NtCreateFile(&handle, access, oa, &iosb, &allocation, 0,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		disposition, options|windows.FILE_SYNCHRONOUS_IO_NONALERT, 0, 0)
	if err != nil {
		return 0, err
	}
	return handle, nil
}

func windowsAccess(flag int) uint32 {
	if flag&os.O_RDWR != 0 {
		return windows.FILE_GENERIC_READ | windows.FILE_GENERIC_WRITE
	}
	if flag&os.O_WRONLY != 0 {
		// os.File.Chmod 在 Windows 上先按句柄读取属性，再修改只读位。
		return windows.FILE_GENERIC_WRITE | windows.FILE_READ_ATTRIBUTES
	}
	return windows.FILE_GENERIC_READ
}

func windowsDisposition(flag int) uint32 {
	switch {
	case flag&os.O_CREATE != 0 && flag&os.O_EXCL != 0:
		return windows.FILE_CREATE
	case flag&os.O_CREATE != 0 && flag&os.O_TRUNC != 0:
		return windows.FILE_OVERWRITE_IF
	case flag&os.O_CREATE != 0:
		return windows.FILE_OPEN_IF
	case flag&os.O_TRUNC != 0:
		return windows.FILE_OVERWRITE
	default:
		return windows.FILE_OPEN
	}
}

type fileRenameInformation struct {
	ReplaceIfExists uint32
	RootDirectory   windows.Handle
	FileNameLength  uint32
	FileName        [1]uint16
}

func renameHandle(source, destinationRoot windows.Handle, destination string) error {
	encoded, err := windows.UTF16FromString(destination)
	if err != nil {
		return err
	}
	nameBytes := (len(encoded) - 1) * 2
	var header fileRenameInformation
	size := int(unsafe.Offsetof(header.FileName)) + nameBytes
	buffer := make([]byte, size)
	info := (*fileRenameInformation)(unsafe.Pointer(&buffer[0]))
	info.ReplaceIfExists = windows.FILE_RENAME_REPLACE_IF_EXISTS
	info.RootDirectory = destinationRoot
	info.FileNameLength = uint32(nameBytes)
	// 缓冲区按目标名称实际长度分配，不能使用 MAX_LONG_PATH 固定数组，
	// 否则启用长路径的 Windows 环境会在重命名时发生越界访问。
	fileName := unsafe.Slice((*uint16)(unsafe.Pointer(&info.FileName[0])), len(encoded)-1)
	copy(fileName, encoded[:len(encoded)-1])
	var iosb windows.IO_STATUS_BLOCK
	if err := windows.NtSetInformationFile(source, &iosb, &buffer[0], uint32(len(buffer)), windows.FileRenameInformation); err != nil {
		return secureWindowsError(err)
	}
	return nil
}

func rootParts(name string) ([]string, error) {
	clean, err := SanitizeRelativePath(name)
	if err != nil {
		return nil, err
	}
	return strings.Split(clean, "/"), nil
}

func secureWindowsError(err error) error {
	if err == nil {
		return nil
	}
	var status windows.NTStatus
	if errors.As(err, &status) {
		switch status {
		case windows.STATUS_REPARSE_POINT_ENCOUNTERED, windows.STATUS_STOPPED_ON_SYMLINK:
			return fmt.Errorf("%w: reparse point is not allowed", ErrPathEscape)
		case windows.STATUS_NO_SUCH_FILE, windows.STATUS_OBJECT_NAME_NOT_FOUND, windows.STATUS_OBJECT_PATH_NOT_FOUND:
			// 统一为 Go 标准不存在错误，调用方无需感知 Windows NT 状态码。
			return fmt.Errorf("%w: %v", os.ErrNotExist, err)
		case windows.STATUS_OBJECT_NAME_COLLISION:
			// O_EXCL 等原子创建场景依赖 os.ErrExist 判断重名冲突。
			return fmt.Errorf("%w: %v", os.ErrExist, err)
		case windows.STATUS_ACCESS_DENIED:
			return fmt.Errorf("%w: %v", os.ErrPermission, err)
		}
	}
	return err
}
