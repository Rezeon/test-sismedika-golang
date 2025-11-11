package models

// buat model sesuai dan tambahkan id
type BookGolang struct {
	ID             string `json:"ID"`
	Title          string `json:"title"`
	Author         string `json:"author"`
	Published_year uint   `json:"published_year"`
}
