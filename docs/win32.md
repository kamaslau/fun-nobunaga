# Win32 wrapper

Implementation notes for `internal/win32`, the private wrapper around the two
Windows DLLs used by the stabilizer. See [README.md](../README.md) for usage,
display settings, crash findings, and build/CI instructions.

## Dependency and syscall choices

The package depends only on the Go standard library. `kernel32.dll` and
`advapi32.dll` are in the Go runtime's known-system-DLL allowlist and load with
`LOAD_LIBRARY_SEARCH_SYSTEM32`, so `golang.org/x/sys/windows` is not needed.

All calls go through `syscall.SyscallN`, the documented non-deprecated
replacement for `syscall.Syscall` / `Syscall6` / ... and `LazyProc.Call`. Every
`uintptr(unsafe.Pointer(...))` conversion is passed directly to `SyscallN`
(annotated `//go:uintptrkeepalive`) so the runtime keeps the referenced Go
memory alive for the duration of the native call.

## Registry coupling

`OpenKey` opens HKCU subkeys in the 64-bit view (`KEY_WOW64_64KEY`, `0x0100`)
because the game's config keys exist only there. `OpenKeyAt` generalizes this to
a supplied root handle (`HKEYCurrentUser` or `HKEYLocalMachine`) so the launcher
can read Steam installation paths from both HKCU and HKLM. `RegKey` exposes
DWORD and NUL-terminated UTF-16LE `REG_SZ` reads/writes plus value deletion.
`GetString` bounds the query at 64 KiB and returns `false` when the value is
absent, oversized, or not a `REG_SZ`; `SetString` encodes with
`syscall.UTF16FromString` and `binary.LittleEndian.PutUint16`.

## Process lookup and time conversion

`FindProcess` walks a `CreateToolhelp32Snapshot` of running processes, matches
the executable name case-insensitively with `strings.EqualFold`, and reads the
creation time via `OpenProcess` + `GetProcessTimes` (falling back to `time.Now()`
if the time query fails).

A `FILETIME` holds 100 ns ticks since 1601-01-01 UTC; `11644473600` seconds
separate that epoch from the Unix epoch. `fileTimeToTime` converts it to
`time.Time`, and `win32_test.go` verifies both the zero value and the vector
`2026-01-01T00:00:00.1234567Z` (`134116992001234567` ticks), along with
UTF-16LE decoding and NUL termination in `utf16BytesToString`.
