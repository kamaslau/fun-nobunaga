//go:build windows

// Package win32 wraps the Windows process and registry APIs used by the
// stabilizer. See docs/win32.md for implementation notes and README.md for
// project context.
package win32

import (
	"encoding/binary"
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")

	procCreateToolhelp32Snapshot = kernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW          = kernel32.NewProc("Process32FirstW")
	procProcess32NextW           = kernel32.NewProc("Process32NextW")
	procCloseHandle              = kernel32.NewProc("CloseHandle")
	procOpenProcess              = kernel32.NewProc("OpenProcess")
	procGetProcessTimes          = kernel32.NewProc("GetProcessTimes")

	procRegOpenKeyExW    = advapi32.NewProc("RegOpenKeyExW")
	procRegSetValueExW   = advapi32.NewProc("RegSetValueExW")
	procRegQueryValueExW = advapi32.NewProc("RegQueryValueExW")
	procRegDeleteValueW  = advapi32.NewProc("RegDeleteValueW")
	procRegCloseKey      = advapi32.NewProc("RegCloseKey")
)

const (
	th32csSnapProcess              = 0x00000002
	processQueryLimitedInformation = 0x00001000

	HKEYCurrentUser  = 0x80000001
	HKEYLocalMachine = 0x80000002

	keyQueryValue = 0x0001
	keySetValue   = 0x0002
	key64BitView  = 0x0100 // KEY_WOW64_64KEY

	regDword = 4
	regSZ    = 1
	errOk    = 0
)

type processEntry32W struct {
	dwSize              uint32
	cntUsage            uint32
	th32ProcessID       uint32
	th32DefaultHeapID   uintptr
	th32ModuleID        uint32
	cntThreads          uint32
	th32ParentProcessID uint32
	pcPriClassBase      int32
	dwFlags             uint32
	szExeFile           [260]uint16
}

type fileTime struct {
	dwLowDateTime  uint32
	dwHighDateTime uint32
}

// ProcessInfo identifies a running process and its creation time.
type ProcessInfo struct {
	PID       uint32
	StartedAt time.Time
}

// RegKey is an open handle to a registry key under HKEY_CURRENT_USER.
// Call Close when done.
type RegKey struct{ h uintptr }

// OpenKey opens a HKCU subkey in the 64-bit registry view.
func OpenKey(subPath string) (*RegKey, error) {
	return OpenKeyAt(HKEYCurrentUser, subPath)
}

// OpenKeyAt opens a subkey under the given root handle in the 64-bit
// registry view. The root must be HKEYCurrentUser or HKEYLocalMachine.
func OpenKeyAt(root uintptr, subPath string) (*RegKey, error) {
	var hKey uintptr
	p := mustUTF16Ptr(subPath)
	ret, _, _ := syscall.SyscallN(procRegOpenKeyExW.Addr(),
		root, uintptr(unsafe.Pointer(p)), 0,
		keyQueryValue|keySetValue|key64BitView, uintptr(unsafe.Pointer(&hKey)))
	if ret != errOk {
		return nil, fmt.Errorf("open %s: errno %d", subPath, ret)
	}
	return &RegKey{hKey}, nil
}

// Close releases the registry key handle.
func (k *RegKey) Close() { syscall.SyscallN(procRegCloseKey.Addr(), k.h) }

// SetDword writes a REG_DWORD value.
func (k *RegKey) SetDword(name string, v uint32) error {
	p := mustUTF16Ptr(name)
	r, _, _ := syscall.SyscallN(procRegSetValueExW.Addr(), k.h, uintptr(unsafe.Pointer(p)), 0,
		regDword, uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Sizeof(v)))
	if r != errOk {
		return fmt.Errorf("set %s: errno %d", name, r)
	}
	return nil
}

// GetDword reads a REG_DWORD value.
func (k *RegKey) GetDword(name string) (uint32, error) {
	p := mustUTF16Ptr(name)
	var v, typ, size uint32
	size = uint32(unsafe.Sizeof(v))
	r, _, _ := syscall.SyscallN(procRegQueryValueExW.Addr(), k.h, uintptr(unsafe.Pointer(p)), 0,
		uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&size)))
	if r != errOk {
		return 0, fmt.Errorf("query %s: errno %d", name, r)
	}
	return v, nil
}

// GetString reads a NUL-terminated REG_SZ value; the bool reports whether it
// was found and within the 64 KiB size bound.
func (k *RegKey) GetString(name string) (string, bool) {
	p := mustUTF16Ptr(name)
	var typ, size uint32
	r, _, _ := syscall.SyscallN(procRegQueryValueExW.Addr(), k.h, uintptr(unsafe.Pointer(p)), 0,
		uintptr(unsafe.Pointer(&typ)), 0, uintptr(unsafe.Pointer(&size)))
	if r != errOk || size == 0 || size > 65536 {
		return "", false
	}
	buf := make([]byte, size)
	r, _, _ = syscall.SyscallN(procRegQueryValueExW.Addr(), k.h, uintptr(unsafe.Pointer(p)), 0, 0,
		uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r != errOk {
		return "", false
	}
	return utf16BytesToString(buf), true
}

// SetString writes a NUL-terminated REG_SZ value.
func (k *RegKey) SetString(name, value string) error {
	p := mustUTF16Ptr(name)
	words, err := syscall.UTF16FromString(value)
	if err != nil {
		return fmt.Errorf("encode %s: %w", name, err)
	}
	data := make([]byte, len(words)*2)
	for i, w := range words {
		binary.LittleEndian.PutUint16(data[i*2:], w)
	}
	r, _, _ := syscall.SyscallN(procRegSetValueExW.Addr(), k.h, uintptr(unsafe.Pointer(p)), 0, regSZ,
		uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
	if r != errOk {
		return fmt.Errorf("set %s: errno %d", name, r)
	}
	return nil
}

// DeleteValue removes a value from the key.
func (k *RegKey) DeleteValue(name string) error {
	p := mustUTF16Ptr(name)
	r, _, _ := syscall.SyscallN(procRegDeleteValueW.Addr(), k.h, uintptr(unsafe.Pointer(p)))
	if r != errOk {
		return fmt.Errorf("delete %s: errno %d", name, r)
	}
	return nil
}

// FindProcess returns the PID and creation time of the first process whose
// executable name matches exeName case-insensitively, or nil if absent.
// See docs/win32.md ("Dependency and syscall choices") for the SyscallN rule.
func FindProcess(exeName string) *ProcessInfo {
	snapshot, _, _ := syscall.SyscallN(procCreateToolhelp32Snapshot.Addr(), th32csSnapProcess, 0)
	if snapshot == 0 || snapshot == uintptr(syscall.InvalidHandle) {
		return nil
	}
	defer syscall.SyscallN(procCloseHandle.Addr(), snapshot)

	var pe processEntry32W
	pe.dwSize = uint32(unsafe.Sizeof(pe))
	ret, _, _ := syscall.SyscallN(procProcess32FirstW.Addr(), snapshot, uintptr(unsafe.Pointer(&pe)))
	if ret == 0 {
		return nil
	}
	for {
		if strings.EqualFold(syscall.UTF16ToString(pe.szExeFile[:]), exeName) {
			pid := pe.th32ProcessID
			hProc, _, _ := syscall.SyscallN(procOpenProcess.Addr(), processQueryLimitedInformation, 0, uintptr(pid))
			var started time.Time
			if hProc != 0 {
				var creation, exitFT, kernelFT, userFT fileTime
				r, _, _ := syscall.SyscallN(procGetProcessTimes.Addr(),
					hProc,
					uintptr(unsafe.Pointer(&creation)),
					uintptr(unsafe.Pointer(&exitFT)),
					uintptr(unsafe.Pointer(&kernelFT)),
					uintptr(unsafe.Pointer(&userFT)),
				)
				if r != 0 {
					started = fileTimeToTime(creation)
				}
				syscall.SyscallN(procCloseHandle.Addr(), hProc)
			}
			if started.IsZero() {
				started = time.Now()
			}
			return &ProcessInfo{PID: pid, StartedAt: started}
		}
		pe = processEntry32W{}
		pe.dwSize = uint32(unsafe.Sizeof(pe))
		ret, _, _ = syscall.SyscallN(procProcess32NextW.Addr(), snapshot, uintptr(unsafe.Pointer(&pe)))
		if ret == 0 {
			break
		}
	}
	return nil
}

func mustUTF16Ptr(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		panic("invalid UTF-16 string: " + s)
	}
	return p
}

func utf16BytesToString(b []byte) string {
	words := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		w := binary.LittleEndian.Uint16(b[i:])
		if w == 0 {
			break
		}
		words = append(words, w)
	}
	return syscall.UTF16ToString(words)
}

func fileTimeToTime(ft fileTime) time.Time {
	ticks := int64(ft.dwHighDateTime)<<32 | int64(ft.dwLowDateTime)
	const epochDiff = 11644473600
	return time.Unix(ticks/10000000-epochDiff, (ticks%10000000)*100)
}
