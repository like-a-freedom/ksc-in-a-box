package secretfile

import (
	"encoding/binary"
	"errors"
	"runtime"
	"syscall"
	"unsafe"
)

// Darwin ACLs can grant additional access without changing the POSIX mode.
// Read ATTR_CMN_EXTENDED_SECURITY on the open descriptor (sys/attr.h).
func checkFileACL(fd, _, _ int, secret bool) error {
	attrs := struct {
		Count, Reserved                       uint16
		Common, Volume, Directory, File, Fork uint32
	}{Count: 5, Common: 0x00400000}
	// A kauth_filesec has at most 128 entries of 24 bytes each.
	var buf [4096]byte
	_, _, errno := syscall.Syscall6(syscall.SYS_FGETATTRLIST, uintptr(fd),
		uintptr(unsafe.Pointer(&attrs)), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0, 0)
	runtime.KeepAlive(&attrs)
	runtime.KeepAlive(&buf)
	if errno != 0 {
		return errno
	}
	return validateDarwinACL(buf[:], secret)
}

// fgetattrlist returns a length and an attrreference_t with an offset
// relative to the reference itself. The referenced layout is in sys/kauth.h.
func validateDarwinACL(buf []byte, secret bool) error {
	const (
		magic  = 0x012cc16d
		header = 44
		entry  = 24
		permit = 1
		deny   = 2
		// Read data, attributes, extended attributes and security, synchronize, generic read.
		readOnly = 1<<1 | 1<<7 | 1<<9 | 1<<11 | 1<<20 | 1<<24
	)
	malformed := errors.New("invalid macOS file ACL")
	if len(buf) < 12 {
		return malformed
	}
	uint32At := binary.NativeEndian.Uint32
	size := int(uint32At(buf))
	start := 4 + int(uint32At(buf[4:]))
	length := int(uint32At(buf[8:]))
	if size < 12 || size > len(buf) {
		return malformed
	}
	if length == 0 {
		return nil
	}
	if start < 12 || length < header || start+length > size {
		return malformed
	}
	sec := buf[start : start+length]
	if uint32At(sec) != magic {
		return malformed
	}
	count := uint32At(sec[36:])
	if count == ^uint32(0) {
		return nil // KAUTH_FILESEC_NOACL
	}
	if count > 128 || length != header+int(count)*entry {
		return malformed
	}
	for i := range int(count) {
		ace := sec[header+i*entry:]
		kind, rights := uint32At(ace[16:])&0xf, uint32At(ace[20:])
		switch kind {
		case deny:
			continue
		case permit:
			// A GUID alone cannot prove that the grant is limited to the
			// service identity. Require mode-only access for secrets.
			if rights != 0 && (secret || rights&^readOnly != 0) {
				return errors.New("macOS file ACL grants additional access")
			}
		default:
			return malformed
		}
	}
	return nil
}
