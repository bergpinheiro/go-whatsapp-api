package send

type BaseRequest struct {
	Phone            string `json:"phone" form:"phone"`
	Duration         *int   `json:"duration,omitempty" form:"duration"`
	IsForwarded      bool   `json:"is_forwarded,omitempty" form:"is_forwarded"`
	MarkChatRead     *bool  `json:"mark_chat_read,omitempty" form:"mark_chat_read"`
	ComposingBeforeSend *bool `json:"composing_before_send,omitempty" form:"composing_before_send"`
}
