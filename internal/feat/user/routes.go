package user

import "net/http"

func RegisterRoutes(mux *http.ServeMux, handler *Handler) {
	mux.HandleFunc("POST /api/v1/auth/signup", handler.Create)
	mux.HandleFunc("POST /api/v1/auth/signin", handler.Authenticate)
}
