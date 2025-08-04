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

//func AddBooks(w http.ResponseWriter, r *http.Request) {
//	title := r.FormValue("title")
//	author := r.FormValue("author")
//	price := r.FormValue("price")
//	sales := r.FormValue("sales")
//	stock := r.FormValue("stock")
//	imgPath := r.FormValue("imgPath")
//	Price, _ := strconv.ParseFloat(price, 64)
//	Sales, _ := strconv.ParseInt(sales, 10, 0)
//	Stock, _ := strconv.ParseInt(stock, 10, 0)
//	book := &model.Book{
//		Title:   title,
//		Author:  author,
//		Price:   Price,
//		Sales:   int(Sales),
//		Stock:   int(Stock),
//		ImgPath: imgPath,
//	}
//	_ = dao.AddBook(book)
//	GetBooks(w, r)
//}

//func HomePage(w http.ResponseWriter, r *http.Request) {
//	pageNo := r.FormValue("pageNo")
//	if pageNo == "" {
//		pageNo = "1"
//	}
//	page, _ := dao.GetPageBooks(pageNo)
//	t := template.Must(template.ParseFiles("views/index.html"))
//	_ = t.Execute(w, page)
//}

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
	price, _ := strconv.ParseFloat(priceStr, 64)
	salesStr := r.FormValue("sales")
	sales, _ := strconv.Atoi(salesStr)
	stockStr := r.FormValue("stock")
	stock, _ := strconv.Atoi(stockStr)
	imgPath := r.FormValue("imgPath")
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
	cookie, _ := r.Cookie("user")
	if cookie != nil {
		cookieValue := cookie.Value
		session, _ := dao.GetSession(cookieValue)
		if session.UserID > 0 {
			page.Login = true
			page.Username = session.Username
		}
	}
	t := template.Must(template.ParseFiles("views/index.html"))
	_ = t.Execute(w, page)
}
