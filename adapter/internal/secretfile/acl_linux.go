//go:build linux

package secretfile

import (
	"encoding/binary"
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	posixACLAccess = "system.posix_acl_access"
	aclVersion     = 0x0002
	aclUserObj     = 0x0001
	aclUser        = 0x0002
	aclGroupObj    = 0x0004
	aclGroup       = 0x0008
	aclMask        = 0x0010
	aclOther       = 0x0020
	maxACLBytes    = 1 << 16
	aclUndefinedID = ^uint32(0)
)

func checkFileACL(fd, runtimeUID, runtimeGID int, secret bool) error {
	// On Linux the group mode bits include the POSIX ACL mask. ReadTrusted
	// already rejects a writable mask, and permits public reads.
	if !secret {
		return nil
	}
	var stat syscall.Stat_t
	if err := syscall.Fstat(fd, &stat); err != nil {
		return fmt.Errorf("inspect ACL owner: %w", err)
	}
	name, err := syscall.BytePtrFromString(posixACLAccess)
	if err != nil {
		return fmt.Errorf("prepare ACL query: %w", err)
	}
	size, _, errno := syscall.Syscall6(syscall.SYS_FGETXATTR, uintptr(fd), uintptr(unsafe.Pointer(name)), 0, 0, 0, 0)
	runtime.KeepAlive(name)
	if errno != 0 {
		if errno == syscall.ENODATA {
			return nil
		}
		return errno
	}
	if size == 0 || size > maxACLBytes {
		return errors.New("POSIX ACL metadata has an invalid size")
	}
	data := make([]byte, int(size))
	read, _, errno := syscall.Syscall6(syscall.SYS_FGETXATTR, uintptr(fd), uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), 0, 0)
	runtime.KeepAlive(name)
	runtime.KeepAlive(data)
	if errno != 0 {
		return errno
	}
	if read != size {
		return errors.New("POSIX ACL metadata changed while being read")
	}
	return validatePOSIXACL(data, int(stat.Uid), int(stat.Gid), runtimeUID, runtimeGID)
}

type posixACLEntry struct {
	tag         uint16
	permissions uint16
	id          uint32
}

func validatePOSIXACL(data []byte, ownerUID, ownerGID, runtimeUID, runtimeGID int) error {
	if len(data) < 4 || (len(data)-4)%8 != 0 || binary.LittleEndian.Uint32(data[:4]) != aclVersion {
		return errors.New("POSIX ACL metadata is malformed")
	}
	entries := make([]posixACLEntry, 0, (len(data)-4)/8)
	mask := uint16(7)
	hasMask := false
	baseEntries := make(map[uint16]bool, 4)
	namedUsers := make(map[uint32]struct{})
	namedGroups := make(map[uint32]struct{})
	hasNamedEntries := false
	for offset := 4; offset < len(data); offset += 8 {
		entry := posixACLEntry{
			tag:         binary.LittleEndian.Uint16(data[offset : offset+2]),
			permissions: binary.LittleEndian.Uint16(data[offset+2 : offset+4]),
			id:          binary.LittleEndian.Uint32(data[offset+4 : offset+8]),
		}
		if entry.permissions&^uint16(7) != 0 {
			return errors.New("POSIX ACL contains invalid permission bits")
		}
		switch entry.tag {
		case aclUserObj, aclGroupObj, aclMask, aclOther:
			if entry.id != aclUndefinedID || baseEntries[entry.tag] {
				return errors.New("POSIX ACL contains an invalid or duplicate base entry")
			}
			baseEntries[entry.tag] = true
			if entry.tag == aclMask {
				mask, hasMask = entry.permissions, true
			}
		case aclUser:
			if entry.id == aclUndefinedID {
				return errors.New("POSIX ACL contains a named user without an ID")
			}
			if _, exists := namedUsers[entry.id]; exists {
				return errors.New("POSIX ACL contains a duplicate named user")
			}
			namedUsers[entry.id] = struct{}{}
			hasNamedEntries = true
		case aclGroup:
			if entry.id == aclUndefinedID {
				return errors.New("POSIX ACL contains a named group without an ID")
			}
			if _, exists := namedGroups[entry.id]; exists {
				return errors.New("POSIX ACL contains a duplicate named group")
			}
			namedGroups[entry.id] = struct{}{}
			hasNamedEntries = true
		default:
			return errors.New("POSIX ACL contains an unknown entry type")
		}
		entries = append(entries, entry)
	}
	for _, tag := range []uint16{aclUserObj, aclGroupObj, aclOther} {
		if !baseEntries[tag] {
			return errors.New("POSIX ACL is missing a required base entry")
		}
	}
	if hasNamedEntries && !hasMask {
		return errors.New("POSIX ACL with named entries is missing its mask")
	}
	for _, entry := range entries {
		effective := entry.permissions
		if entry.tag == aclUser || entry.tag == aclGroup || entry.tag == aclGroupObj {
			effective &= mask
		}
		if effective == 0 {
			continue
		}
		switch entry.tag {
		case aclUser:
			if entry.id != 0 && int(entry.id) != ownerUID && int(entry.id) != runtimeUID {
				return errors.New("POSIX ACL grants access to an unauthorized user")
			}
		case aclGroup:
			if int(entry.id) != runtimeGID {
				return errors.New("POSIX ACL grants access to an unauthorized group")
			}
		case aclGroupObj:
			if int(ownerGID) != runtimeGID {
				return errors.New("POSIX ACL grants access to an unauthorized owning group")
			}
		case aclOther:
			return errors.New("POSIX ACL grants access to other users")
		}
	}
	return nil
}
