package entities

type Address struct {
	Line1   string `json:"line_1,omitempty"`
	Line2   string `json:"line_2,omitempty"`
	Line3   string `json:"line_3,omitempty"`
	City    string `json:"city,omitempty"`
	State   string `json:"state,omitempty"`
	Zip     string `json:"zip,omitempty"`
	Country string `json:"country,omitempty"`
}
