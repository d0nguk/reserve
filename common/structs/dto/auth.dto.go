package dto

type LoginRequest struct {
	Id       string `json:"id"`
	Password string `json:"password"`
}

type LoginTokenRequest struct {
	Id string `json:"id"`
}

type LoginResponse struct {
	Id         string `json:"id"`
	Name       string `json:"name"`
	Permission string `json:"permission"`
	Token      string `json:"token"`
}
