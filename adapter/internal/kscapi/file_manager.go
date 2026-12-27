package kscapi

import (
	jsontext "encoding/json/jsontext"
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

func BuildFileManagerSaveFileRequest(fileID, tempFileID string) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wstrFileId", fileID); err != nil {
		return nil, err
	}
	if err := deliveryRequireNonEmpty("wstrTempFileId", tempFileID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrFileId": fileID, "wstrTempFileId": tempFileID}, nil
}

func BuildFileManagerSetAttributesRequest(fileID string, params map[string]any) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wstrFileId", fileID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrFileId": fileID, "pParams": deliveryEnsureMap(params)}, nil
}

func BuildFileManagerDeleteFileRequest(fileID string) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wstrFileId", fileID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrFileId": fileID}, nil
}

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

func DecodeFileManagerFiles(env Envelope) ([]map[string]jsontext.Value, error) {
	return deliveryDecodeParamsSlice(env.PxgRetVal)
}

func DecodeBinaryRetVal(env Envelope) ([]byte, error) {
	if len(env.PxgRetVal) == 0 {
		return nil, ErrMalformedResponse
	}
	return deliveryDecodeBinary(env.PxgRetVal)
}
