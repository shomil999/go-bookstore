package controllers

import (
	"encoding/json"
	"fmt"
	"github.com/gorilla/mux"
	"net/http"
	"strconv"
	"github.com/shomil999/go-bookstore/pkg/utils"
	"github.com/shomil999/go-bookstore/pkg/models"
)

func GetBooks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	newBooks := models.GetBooks()
	res, _ := json.Marshal(newBooks)
	w.WriteHeader(http.StatusOK)
	w.Write(res)
} 

func GetBookById(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Cpntent-Type", "application/json")
	params := mux.Vars(r)
	bookId := params["bookId"]
	Id,err := strconv.ParseInt(bookId,0,0)
	if err!=nil {
		fmt.Println("Error while parsing")
	}
	newBook,_ := models.GetBookById(Id)
	res,_ := json.Marshal(newBook)
	w.WriteHeader((http.StatusOK))
	w.Write(res)
}

func CreateBook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	newBook := &models.Book{} // utils ParseBody will parse request and update this object from the request. It is used as reference (&) to reflect the updated values from ParseBody utils
	utils.ParseBody(r, newBook)
	b := newBook.CreateBook()
	res, _ := json.Marshal(b)
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func DeleteBookById(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	bookId := params["bookId"]
	Id, err := strconv.ParseInt(bookId,0,0)
	if err!=nil {
		fmt.Println("Error while parsing")
	}
	b := models.DeleteBookById(Id)
	res, _ := json.Marshal(b)
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func UpdateBookById(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	newBook := &models.Book{}
	utils.ParseBody(r, newBook)	 // create newBook oject from request

	params := mux.Vars(r)
	bookId := params["bookId"]
	Id, err := strconv.ParseInt(bookId,0,0)
	if err!=nil {
		fmt.Println("Error while parsing")
	}
	oldBook, db := models.GetBookById(Id) //Find book and update its details
	if newBook.Name != "" {
		oldBook.Name = newBook.Name
	}
	if newBook.Author != "" {
		oldBook.Author = newBook.Author
	}
	if newBook.Publication != "" {
		oldBook.Publication = newBook.Publication
	}
	db.Save(&oldBook)
	res, _ := json.Marshal(oldBook)
	w.WriteHeader(http.StatusOK)
	w.Write(res)
} 