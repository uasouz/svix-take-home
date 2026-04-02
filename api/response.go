package api

type Response struct {
	Data       any         `json:"data"`
	Error      string      `json:"error"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

type Pagination struct {
	Total int `json:"total"`
	Page  int `json:"page"`
	Limit int `json:"limit"`
}
