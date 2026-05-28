package send

type PollVoteRequest struct {
	BaseRequest
	PollMessageID string   `json:"poll_message_id" form:"poll_message_id"`
	Options       []string `json:"options" form:"options"`
	PollFromMe    *bool    `json:"poll_from_me,omitempty" form:"poll_from_me"`
	PollSender    string   `json:"poll_sender,omitempty" form:"poll_sender"`
}
