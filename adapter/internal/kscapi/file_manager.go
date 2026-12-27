package kscapi

import (
	"errors"
)

const (
	MethodFileManagerSaveFile          = "/api/v1.0/FileManager.SaveFile"
	MethodFileManagerSetFileAttributes = "/api/v1.0/FileManager.SetFileAttributes"
	MethodFileManagerDeleteFile        = "/api/v1.0/FileManager.DeleteFile"
	MethodFileManagerGetFiles          = "/api/v1.0/FileManager.GetFiles"
	MethodFileManagerGetFileData       = "/api/v1.0/FileManager.GetFileData"
	MethodFileManagerGetFileData2      = "/api/v1.0/FileManager.GetFileData2"
)

// --- FileManager (6) ---

func BuildFileManagerGetFileDataRequest(fileID string, offset, size int) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wstrFileId", fileID); err != nil {
		return nil, err
	}
	if offset < 0 || size <= 0 {
		return nil, errors.New("kscapi: delivery FileManager.GetFileData requires offset >= 0 and size > 0")
	}
	return map[string]any{"wstrFileId": fileID, "lBuffOffset": offset, "lBuffSize": size}, nil
}

func BuildFileManagerGetFileData2Request(fileID string, offset, size int64) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wstrFileId", fileID); err != nil {
		return nil, err
	}
	if offset < 0 || size <= 0 {
		return nil, errors.New("kscapi: delivery FileManager.GetFileData2 requires offset >= 0 and size > 0")
	}
	return map[string]any{"wstrFileId": fileID, "llBuffOffset": offset, "llBuffSize": size}, nil
}

func DecodeBinaryRetVal(env Envelope) ([]byte, error) {
	if len(env.PxgRetVal) == 0 {
		return nil, ErrMalformedResponse
	}
	return deliveryDecodeBinary(env.PxgRetVal)
}
