package storage

import (
	"book-management-api/models"

	"sync"
)

//karena project ini tidak menggunakan database
//maka sesuai permintaan hrd untuk di taruh storeage slice/map

//var Book = make(map[string]models.BookGolang)

// ini akan membuat instance sigleton struk ini memegang in memory app
type BookStorage struct {
	Books map[string]models.BookGolang
}

// variabel privat yang memegang satusatunya instance bookstore
var BookStore *BookStorage

// untuk memastikan bahwa instance dilakukan 1 kali
var once sync.Once

// untuk mengembalikan instance tunggal dari bookstorage
func NewStoreBook() *BookStorage {
	once.Do(func() {
		//inisialisasi map dalam bookstorage
		BookStore = &BookStorage{
			Books: make(map[string]models.BookGolang),
		}
	})
	return BookStore
}
