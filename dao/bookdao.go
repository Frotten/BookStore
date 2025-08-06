package dao

import (
	"BookCity2/model"
	"BookCity2/utils"
	"strconv"
)

const pageSize int64 = 4

func GetBooks() ([]*model.Book, error) {
	Query := "SELECT id, title, author, price, sales, stock ,img FROM book"
	rows, err := utils.Db.Query(Query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var books []*model.Book
	for rows.Next() {
		var book model.Book
		_ = rows.Scan(&book.ID, &book.Title, &book.Author, &book.Price, &book.Sales, &book.Stock, &book.ImgPath)
		books = append(books, &book)
	}
	return books, nil
}

func AddBook(book *model.Book) error {
	Query := "INSERT INTO book (title, author, price, sales, stock, img) VALUES (?, ?, ?, ?, ?, ?)"
	_, err := utils.Db.Exec(Query, book.Title, book.Author, book.Price, book.Sales, book.Stock, book.ImgPath)
	return err
}

func DeleteBook(id int) error {
	Query := "DELETE FROM book WHERE id=?"
	_, err := utils.Db.Exec(Query, id)
	return err
}

func GetBookById(id int) (*model.Book, error) {
	Query := "SELECT title, author, price, sales, stock ,img FROM book WHERE id=?"
	row := utils.Db.QueryRow(Query, id)
	var title, author, imgPath string
	var price float64
	var sales, stock int
	err := row.Scan(&title, &author, &price, &sales, &stock, &imgPath)
	if err != nil {
		return nil, err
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
	return book, nil
}

func UpdateBook(book *model.Book) error {
	Query := "UPDATE book SET title=?, author=?, price=?, sales=?, stock=? WHERE id=?"
	_, err := utils.Db.Exec(Query, book.Title, book.Author, book.Price, book.Sales, book.Stock, book.ID)
	return err
}

func GetPageBooks(pageNo string) (*model.Page, error) {
	Query := "SELECT COUNT(*) FROM book"
	var totalRecord int64
	_ = utils.Db.QueryRow(Query).Scan(&totalRecord)
	var totalPage int64
	if totalRecord%pageSize == 0 {
		totalPage = totalRecord / pageSize
	} else {
		totalPage = totalRecord/pageSize + 1
	}
	IpageNo, _ := strconv.Atoi(pageNo)
	if IpageNo <= 0 {
		IpageNo = 1
	}
	if IpageNo > int(totalPage) {
		IpageNo = int(totalPage)
	}
	Query = "SELECT id, title, author, price, sales, stock ,img FROM book LIMIT ?, ?"
	row, err := utils.Db.Query(Query, int64(IpageNo-1)*pageSize, pageSize)
	if err != nil {
		return nil, err
	}
	var books []*model.Book
	for row.Next() {
		book := &model.Book{}
		_ = row.Scan(&book.ID, &book.Title, &book.Author, &book.Price, &book.Sales, &book.Stock, &book.ImgPath)
		books = append(books, book)
	}
	page := &model.Page{
		Books:       books,
		PageNo:      int64(IpageNo),
		PageSize:    pageSize,
		TotalPageNo: totalPage,
		TotalRecord: totalRecord,
	}
	return page, nil
}

func GetPageBookByPrice(pageNo, minPrice, maxPrice string) (*model.Page, error) {
	IpageNo, _ := strconv.Atoi(pageNo)
	miniPrice, _ := strconv.ParseFloat(minPrice, 64)
	maxiPrice, _ := strconv.ParseFloat(maxPrice, 64)
	if maxiPrice < miniPrice {
		maxiPrice = miniPrice
	}
	Query := "SELECT COUNT(*) FROM book WHERE Price BETWEEN ? AND ?"
	var totalRecord int64
	_ = utils.Db.QueryRow(Query, miniPrice, maxiPrice).Scan(&totalRecord)
	if totalRecord <= 0 {
		return &model.Page{
			Books:       []*model.Book{},
			PageNo:      1,
			PageSize:    4,
			TotalPageNo: 0,
			TotalRecord: 0,
			MinPrice:    minPrice,
			MaxPrice:    maxPrice,
		}, nil
	}
	var pageSize int64 = 4
	var totalPage int64
	if totalRecord%pageSize == 0 {
		totalPage = totalRecord / pageSize
	} else {
		totalPage = totalRecord/pageSize + 1
	}
	if IpageNo <= 0 {
		IpageNo = 1
	}
	if IpageNo > int(totalPage) {
		IpageNo = int(totalPage)
	}
	Query = "SELECT id, title, author, price, sales, stock ,img FROM book WHERE Price BETWEEN ? AND ? LIMIT ?, ?"
	row, err := utils.Db.Query(Query, miniPrice, maxiPrice, int64(IpageNo-1)*pageSize, pageSize)
	if err != nil {
		return nil, err
	}
	var books []*model.Book
	for row.Next() {
		book := &model.Book{}
		_ = row.Scan(&book.ID, &book.Title, &book.Author, &book.Price, &book.Sales, &book.Stock, &book.ImgPath)
		books = append(books, book)
	}
	page := &model.Page{
		Books:       books,
		PageNo:      int64(IpageNo),
		PageSize:    pageSize,
		TotalPageNo: totalPage,
		TotalRecord: totalRecord,
		MinPrice:    minPrice,
		MaxPrice:    maxPrice,
	}
	return page, nil
}
