package handler

// messageResponse is a small acknowledgement returned by the account endpoints.
type messageResponse struct {
	Message string `json:"message"`
}
