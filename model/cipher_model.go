package model

type CipherRequest struct {
	Text string `json:"text" binding:"required"`
	Shift int `json:"shift" binding:"required"`
}

type CipherResponse struct {
	Result string `json:"result"`
}