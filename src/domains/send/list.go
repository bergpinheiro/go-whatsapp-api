package send

type ListRowItem struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
}

type ListSectionItem struct {
	Title string        `json:"title"`
	Rows  []ListRowItem `json:"rows"`
}

type ListRequest struct {
	BaseRequest
	Title       string            `json:"title" form:"title"`
	Description string            `json:"description,omitempty" form:"description"`
	Footer      string            `json:"footer,omitempty" form:"footer"`
	ButtonText  string            `json:"button_text" form:"button_text"`
	Sections    []ListSectionItem `json:"sections" form:"sections"`
}
