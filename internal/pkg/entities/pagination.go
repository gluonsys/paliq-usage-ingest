package entities

// swagger:model Pagination
type Pagination struct {
	TotalCount int   `json:"total_count"`
	Links      Links `json:"_links"`
}

// swagger:model
type Links struct {
	First    string `json:"first,omitempty"`
	Previous string `json:"previous,omitempty"`
	Next     string `json:"next,omitempty"`
	Last     string `json:"last,omitempty"`
}

// swagger:response apiResponse
type ApiResponse struct {
	Pagination   *Pagination `json:"_pagination,omitempty"`
	Result       interface{} `json:"result"`
	ErrorMessage string      `json:"error_message,omitempty"`
}
