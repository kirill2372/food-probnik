package dto

type ErrorResponse struct {
    Error string `json:"error"`
}

type SuccessResponse struct {
    Data interface{} `json:"data"`
}
type AuthResponse struct {
    ID    int64  `json:"id"`
    Email string `json:"email"`
    Token string `json:"token,omitempty"`
}