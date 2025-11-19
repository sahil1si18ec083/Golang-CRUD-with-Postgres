package models

import (
	"fmt"

	"github.com/akhil/go-bookstore/pkg/config"
	"gorm.io/gorm"
)

var db *gorm.DB

type Book struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `json:"name"`
	Author      string `json:"author"`
	Publication string `json:"publication"`
}

func (b *Book) CreateBook() {
	fmt.Println("DB =", db)
	result := db.Create(b)
	fmt.Println("Error:", result.Error)
	fmt.Println("Rows:", result.RowsAffected)
}
func (b *Book) UpdateBook() {
	db.Create(&b)
}
func (b *Book) DeleteBook(ID int64) {
	db.Where("ID=?", ID).Delete(b)

}
func GetAllBooks() []Book {
	var Books []Book
	db.Find(&Books)
	return Books
}
func GetBookById(ID int64) Book {
	var ans Book
	db.Where("ID=?", ID).Find(&ans)
	return ans

}
func init() {

	config.Connect()

	db = config.GetDB()
	db.AutoMigrate(&Book{})

}
