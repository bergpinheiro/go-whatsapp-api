package send

import "mime/multipart"

type PtvRequest struct {
	BaseRequest
	Caption  string                `json:"caption" form:"caption"`
	Video    *multipart.FileHeader `json:"video" form:"video"`
	VideoURL *string               `json:"video_url" form:"video_url"`
}
