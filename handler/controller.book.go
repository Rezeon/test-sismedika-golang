package handler

import (
	"book-management-api/models"
	"book-management-api/storage"
	"book-management-api/utils"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/google/uuid"
)

// struct yang memegang dependensi storage Singleton
type BookHandler struct {
	Store *storage.BookStorage
}

// constructor untuk bookHandler
func NewBookHandler(store *storage.BookStorage) *BookHandler {
	return &BookHandler{Store: store}
}

func (h *BookHandler) CreateBook(w http.ResponseWriter, r *http.Request) {
	//panggil model dahulu dan simpan di model
	var newBook models.BookGolang

	//bind data json ke model jika salah format akan return
	if err := render.DecodeJSON(r.Body, &newBook); err != nil {
		utils.RespondWithError(w, r, http.StatusBadRequest, "invalid format atau tidak sesuai")
		return
	}

	if newBook.Title == "" || newBook.Author == "" || newBook.Published_year == 0 {
		http.Error(w, "title harus di isi", http.StatusBadRequest) // ini auntuk mengecek agar semua field terisi
		return
	}

	// ini akan menyimpan dengan id unik untuk setiap yang disimpan
	newBook.ID = uuid.New().String()
	//setalah itu akan disimpan
	h.Store.Books[newBook.ID] = newBook
	//untuk set header dan untuk mengirim jika status 201 atau berhasil
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	//setelah semua berhasil akan dikirim kembali buku yang baru disimpan
	render.JSON(w, r, newBook)
}

func (h *BookHandler) GetBook(w http.ResponseWriter, r *http.Request) {
	// saya deklarasi slice kosong untuk menyimpan semua  buku
	var books []models.BookGolang
	// kita loop agar bisa mengetahui semua book yang ada di storage
	for _, book := range h.Store.Books {
		//setiap loop akan disimpan ke slice books
		books = append(books, book)
	}
	//jika sudah akan dikirim status ok 200
	render.JSON(w, r, books)
}

func (h *BookHandler) GetBookById(w http.ResponseWriter, r *http.Request) {
	//ambil id dari url
	bookId := chi.URLParam(r, "id")
	//jika sudah kita cari di storage jika tidak ada akan mengembarikan false
	book, found := h.Store.Books[bookId]
	//jika tidak ada akan diberi status error tidak ditemukan
	if !found {
		utils.RespondWithError(w, r, http.StatusNotFound, "Book not found atau tidak ditemukan")
		return
	}
	//jika ditemukan akan dikirim status 200
	render.JSON(w, r, book)
}

func (h *BookHandler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	// deklasikan model
	var update models.BookGolang
	// saya ambil id dari url
	bookId := chi.URLParam(r, "id")
	//cari buku ada atau tidak
	oldBook, found := h.Store.Books[bookId]
	//jika tidak ada akan diberi status error tidak ditemukan
	if !found {
		utils.RespondWithError(w, r, http.StatusNotFound, "Book not found atau tidak ditemukan")
		return
	}
	//kita bind data json ke model
	if err := render.DecodeJSON(r.Body, &update); err != nil {
		//jika salah invalid atau tidak sesuai akan di return
		utils.RespondWithError(w, r, http.StatusBadRequest, "invalid format atau tidak sesuai")
		return
	}
	//set id lama di buku baru
	update.ID = oldBook.ID
	//jika sudah akan di update sesuai id tadi
	h.Store.Books[bookId] = update

	//jika ditemukan akan dikirim status 200
	w.WriteHeader(http.StatusCreated)
	render.JSON(w, r, update)
}

func (h *BookHandler) DeleteBook(w http.ResponseWriter, r *http.Request) {
	//ambil id buku dari url
	bookId := chi.URLParam(r, "id")
	//cari buku ada atau tidak
	_, found := h.Store.Books[bookId]
	//jika tidak ada akan diberi status error tidak ditemukan
	if !found {
		utils.RespondWithError(w, r, http.StatusNotFound, "Book not found atau tidak ditemukan")
		return
	}
	//jika ada akan di hapus
	delete(h.Store.Books, bookId)
	render.Status(r, http.StatusNoContent)
}
