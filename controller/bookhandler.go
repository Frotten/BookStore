package controller

import (
	"BookCity2/dao"
	"BookCity2/model"
	"html/template"
	"net/http"
	"strconv"
)

func GetBooks(w http.ResponseWriter, r *http.Request) {
	books, _ := dao.GetBooks()
	t := template.Must(template.ParseFiles("views/pages/manager/book_manager.html"))
	_ = t.Execute(w, books)
}

func DeleteBook(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("ID")
	id, _ := strconv.Atoi(idStr)
	_ = dao.DeleteBook(id)
	GetPageBooks(w, r)
}

func UpdateBookPage(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("ID")
	if idStr == "" {
		t := template.Must(template.ParseFiles("views/pages/manager/book_edit.html"))
		_ = t.Execute(w, "")
		return
	}
	id, _ := strconv.Atoi(idStr)
	book, _ := dao.GetBookById(id)
	if book.ID > 0 {
		t := template.Must(template.ParseFiles("views/pages/manager/book_edit.html"))
		_ = t.Execute(w, book)
	}
}

func UpdateBook(w http.ResponseWriter, r *http.Request) {
	IdStr := r.FormValue("id")
	id, _ := strconv.Atoi(IdStr)
	title := r.FormValue("title")
	author := r.FormValue("author")
	priceStr := r.FormValue("price")
	price, err := strconv.ParseFloat(priceStr, 64)
	if price <= 0 || err != nil {
		price = 0
	}
	salesStr := r.FormValue("sales")
	sales, _ := strconv.Atoi(salesStr)
	stockStr := r.FormValue("stock")
	stock, _ := strconv.Atoi(stockStr)
	if sales <= 0 {
		sales = 0
	}
	if stock <= 0 {
		stock = 0
	}
	imgPath := r.FormValue("imgPath")
	if imgPath == "" {
		imgPath = "static/img/default.jpg"
	}
	book := &model.Book{
		ID:      id,
		Title:   title,
		Author:  author,
		Price:   price,
		Sales:   sales,
		Stock:   stock,
		ImgPath: imgPath,
	}
	if book.ID > 0 {
		_ = dao.UpdateBook(book)
		CartItems, _ := dao.GetCartItemByBookID(book.ID)
		BookIDStr := strconv.Itoa(book.ID)
		for _, V := range CartItems {
			_ = dao.UpdateCartItem(int(V.Count), BookIDStr, V.CartID)
			Cart, _ := dao.GetCartByCartID(V.CartID)
			_ = dao.UpdateCart(Cart)
		}
	} else {
		_ = dao.AddBook(book)
	}
	GetPageBooks(w, r)
}

func GetPageBooks(w http.ResponseWriter, r *http.Request) {
	pageNo := r.FormValue("pageNo")
	if pageNo == "" {
		pageNo = "1"
	}
	page, _ := dao.GetPageBooks(pageNo)
	t := template.Must(template.ParseFiles("views/pages/manager/book_manager.html"))
	_ = t.Execute(w, page)
}

func GetPageBookByPrice(w http.ResponseWriter, r *http.Request) {
	pageNo := r.FormValue("pageNo")
	if pageNo == "" {
		pageNo = "1"
	}
	minPrice := r.FormValue("minPrice")
	maxPrice := r.FormValue("maxPrice")
	var page *model.Page
	if maxPrice == "" && minPrice == "" {
		page, _ = dao.GetPageBooks(pageNo)
	} else {
		page, _ = dao.GetPageBookByPrice(pageNo, minPrice, maxPrice)
		page.MinPrice = minPrice
		page.MaxPrice = maxPrice
	}
	flag, session := dao.IsLogin(r)
	if flag {
		page.Login = true
		page.Username = session.Username
	}
	t := template.Must(template.ParseFiles("views/index.html"))
	_ = t.Execute(w, page)
}
