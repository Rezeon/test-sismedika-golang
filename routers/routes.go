package routers

import (
	"book-management-api/handler"
	"book-management-api/storage"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func SetupRouter() *chi.Mux {
	//agar hanya ada satu instace storage
	bookStore := storage.NewStoreBook()
	//untuk memasukan bookstore ke newbookhandler
	bookHandler := handler.NewBookHandler(bookStore)

	r := chi.NewRouter()

	r.Use(middleware.Logger) //untuk logger
	r.Use(middleware.Recoverer)

	r.Route("/books", func(r chi.Router) {
		// GET /books
		r.Get("/", bookHandler.GetBook)
		// GET /books/{id}
		r.Get("/{id}", bookHandler.GetBookById)
		// POST /books
		r.Post("/", bookHandler.CreateBook)
		// PUT /books/{id}
		r.Put("/{id}", bookHandler.UpdateBook)
		// DELETE /books/{id}
		r.Delete("/{id}", bookHandler.DeleteBook)
	})

	return r
}
