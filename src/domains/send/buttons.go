package send

type ButtonItem struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type ButtonsRequest struct {
	BaseRequest
	Text    string       `json:"text" form:"text"`
	Footer  string       `json:"footer,omitempty" form:"footer"`
	Header  string       `json:"header,omitempty" form:"header"`
	Buttons []ButtonItem `json:"buttons" form:"buttons"`
}
