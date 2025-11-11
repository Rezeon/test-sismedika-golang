package utils

import (
	"net/http"

	"github.com/go-chi/render"
)

// kode ini agar tidak mengulangi code yang sama respon error
func RespondWithError(w http.ResponseWriter, r *http.Request, code int, message string) {
	render.Status(r, code)
	render.JSON(w, r, map[string]string{"error": message})
}
