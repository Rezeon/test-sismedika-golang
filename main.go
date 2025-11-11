package main

import (
	"book-management-api/routers"
	"fmt"
	"net/http"
)

func main() {
	// Gunakan chi untuk membuat router baru
	r := routers.SetupRouter()

	fmt.Println("Server listening on :8080")
	// Jalankan server
	http.ListenAndServe(":8080", r)
}
