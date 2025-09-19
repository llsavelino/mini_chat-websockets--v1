package repository

type Message struct {
	User    string `json:"user"`
	Content string `json:"message"`
}

type LoginRequest struct {
	User string `json:"user"`
}
