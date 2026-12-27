package kscapi

import "errors"

const (
	MethodFilesAcceptorInitiateFileUpload = "/api/v1.0/FilesAcceptor.InitiateFileUpload"
	MethodFilesAcceptorCancelFileUpload   = "/api/v1.0/FilesAcceptor.CancelFileUpload"
)

// --- FilesAcceptor (2) ---

type InitiateFileUploadResponse struct {
	FileID    string
	UploadURL string
}

func BuildInitiateFileUploadRequest(isArchive bool, fileSize uint64) (map[string]any, error) {
	if fileSize == 0 {
		return nil, errors.New("kscapi: delivery FilesAcceptor.InitiateFileUpload requires fileSize > 0")
	}
	return map[string]any{"bIsArchive": isArchive, "qwFileSize": fileSize}, nil
}

func DecodeInitiateFileUploadResponse(body []byte) (InitiateFileUploadResponse, error) {
	obj, err := deliveryDecodeRawObject(body)
	if err != nil {
		return InitiateFileUploadResponse{}, err
	}
	fileID, okID, err := deliveryOptString(obj["wstrFileId"])
	if err != nil || !okID || fileID == "" {
		return InitiateFileUploadResponse{}, ErrMalformedResponse
	}
	url, okURL, err := deliveryOptString(obj["wstrUploadURL"])
	if err != nil || !okURL || url == "" {
		return InitiateFileUploadResponse{}, ErrMalformedResponse
	}
	return InitiateFileUploadResponse{FileID: fileID, UploadURL: url}, nil
}

func BuildCancelFileUploadRequest(fileID string) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wstrFileId", fileID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrFileId": fileID}, nil
}
