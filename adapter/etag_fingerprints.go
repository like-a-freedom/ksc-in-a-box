package kscapiadapter

// GroupFingerprintETag builds a strong fp1 ETag over canonical writable group fields.
func GroupFingerprintETag(parentID int, name string) (ETag, error) {
	return NewFingerprintETag(map[string]any{
		"kind":      "group",
		"parent_id": parentID,
		"name":      name,
	})
}

// DeviceFingerprintETag builds a strong fp1 ETag over canonical writable device fields.
func DeviceFingerprintETag(groupID int, displayName string) (ETag, error) {
	return NewFingerprintETag(map[string]any{
		"kind":         "device",
		"group_id":     groupID,
		"display_name": displayName,
	})
}
