//go:build linux

package secretfile

import (
	"encoding/binary"
	"testing"
)

func TestValidatePOSIXACL(t *testing.T) {
	cases := []struct {
		name    string
		entries []posixACLEntry
		wantErr bool
	}{
		{
			name: "runtime user and group entries allowed",
			entries: []posixACLEntry{
				{tag: aclUserObj, permissions: 6, id: aclUndefinedID},
				{tag: aclUser, permissions: 4, id: 1001},
				{tag: aclGroupObj, permissions: 4, id: aclUndefinedID},
				{tag: aclGroup, permissions: 4, id: 1002},
				{tag: aclMask, permissions: 4, id: aclUndefinedID},
				{tag: aclOther, permissions: 0, id: aclUndefinedID},
			},
		},
		{
			name: "unauthorized user denied",
			entries: []posixACLEntry{
				{tag: aclUserObj, permissions: 6, id: aclUndefinedID},
				{tag: aclUser, permissions: 4, id: 2001},
				{tag: aclGroupObj, permissions: 4, id: aclUndefinedID},
				{tag: aclMask, permissions: 4, id: aclUndefinedID},
				{tag: aclOther, permissions: 0, id: aclUndefinedID},
			},
			wantErr: true,
		},
		{
			name: "mask removes unauthorized access",
			entries: []posixACLEntry{
				{tag: aclUserObj, permissions: 6, id: aclUndefinedID},
				{tag: aclUser, permissions: 4, id: 2001},
				{tag: aclGroupObj, permissions: 4, id: aclUndefinedID},
				{tag: aclMask, permissions: 0, id: aclUndefinedID},
				{tag: aclOther, permissions: 0, id: aclUndefinedID},
			},
		},
		{
			name: "missing required entry denied",
			entries: []posixACLEntry{
				{tag: aclUserObj, permissions: 6, id: aclUndefinedID},
				{tag: aclGroupObj, permissions: 4, id: aclUndefinedID},
			},
			wantErr: true,
		},
		{
			name: "mask never removes other access",
			entries: []posixACLEntry{
				{tag: aclUserObj, permissions: 6, id: aclUndefinedID},
				{tag: aclGroupObj, permissions: 0, id: aclUndefinedID},
				{tag: aclMask, permissions: 0, id: aclUndefinedID},
				{tag: aclOther, permissions: 4, id: aclUndefinedID},
			}, wantErr: true,
		},
		{
			name: "explicit root allowed",
			entries: []posixACLEntry{
				{tag: aclUserObj, permissions: 6, id: aclUndefinedID},
				{tag: aclUser, permissions: 4, id: 0},
				{tag: aclGroupObj, permissions: 0, id: aclUndefinedID},
				{tag: aclMask, permissions: 4, id: aclUndefinedID},
				{tag: aclOther, permissions: 0, id: aclUndefinedID},
			},
		},
		{
			name: "other users denied",
			entries: []posixACLEntry{
				{tag: aclUserObj, permissions: 6, id: aclUndefinedID},
				{tag: aclGroupObj, permissions: 4, id: aclUndefinedID},
				{tag: aclOther, permissions: 4, id: aclUndefinedID},
			},
			wantErr: true,
		},
		{
			name: "named entries require mask",
			entries: []posixACLEntry{
				{tag: aclUserObj, permissions: 6, id: aclUndefinedID},
				{tag: aclUser, permissions: 4, id: 1001},
				{tag: aclGroupObj, permissions: 4, id: aclUndefinedID},
				{tag: aclOther, permissions: 0, id: aclUndefinedID},
			},
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validatePOSIXACL(encodeTestACL(tc.entries), 1001, 1002, 1001, 1002)
			if (err != nil) != tc.wantErr {
				t.Fatalf("validatePOSIXACL() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func encodeTestACL(entries []posixACLEntry) []byte {
	data := make([]byte, 4+len(entries)*8)
	binary.LittleEndian.PutUint32(data[:4], aclVersion)
	for i, entry := range entries {
		offset := 4 + i*8
		binary.LittleEndian.PutUint16(data[offset:offset+2], entry.tag)
		binary.LittleEndian.PutUint16(data[offset+2:offset+4], entry.permissions)
		binary.LittleEndian.PutUint32(data[offset+4:offset+8], entry.id)
	}
	return data
}
