package dao

import (
	"BookCity2/model"
	"BookCity2/utils"
	"strconv"
)

func AddCartItem(cartItem *model.CartItem) error {
	Query := "INSERT INTO cart_items (count, amount, book_id, cart_id) value(?, ?, ?, ?)"
	_, err := utils.Db.Exec(Query, cartItem.Count, cartItem.GetAmount(), cartItem.Book.ID, cartItem.CartID)
	return err
}

func GetCartItemByBookIDAndCartID(bookID, cartID string) (*model.CartItem, error) {
	Query := "SELECT id, count, amount, cart_id FROM cart_items WHERE book_id = ? AND cart_id = ?"
	cartItem := &model.CartItem{}
	BookID, _ := strconv.Atoi(bookID)
	Book, _ := GetBookById(BookID)
	err := utils.Db.QueryRow(Query, bookID, cartID).Scan(&cartItem.CartItemID, &cartItem.Count, &cartItem.Amount, &cartItem.CartID)
	if err != nil {
		return nil, err
	}
	cartItem.Book = Book
	return cartItem, nil
}

func GetCartItemByBookID(BookID int) ([]*model.CartItem, error) {
	Query := "SELECT id, count, amount, cart_id FROM cart_items WHERE book_id = ?"
	rows, err := utils.Db.Query(Query, BookID)
	if err != nil {
		return nil, err
	}
	var cartItems []*model.CartItem
	for rows.Next() {
		var bookID int
		cartItem := &model.CartItem{}
		err := rows.Scan(&cartItem.CartItemID, &cartItem.Count, &cartItem.Amount, &cartItem.CartID)
		if err != nil {
			return nil, err
		}
		Book, _ := GetBookById(bookID)
		cartItem.Book = Book
		cartItems = append(cartItems, cartItem)
	}
	return cartItems, nil
}

func GetCartItemByCartID(cartID string) ([]*model.CartItem, error) {
	Query := "SELECT id, count, amount, book_id, cart_id FROM cart_items WHERE cart_id = ?"
	rows, err := utils.Db.Query(Query, cartID)
	if err != nil {
		return nil, err
	}
	var cartItems []*model.CartItem
	for rows.Next() {
		var bookID int
		cartItem := &model.CartItem{}
		err := rows.Scan(&cartItem.CartItemID, &cartItem.Count, &cartItem.Amount, &bookID, &cartItem.CartID)
		if err != nil {
			return nil, err
		}
		Book, _ := GetBookById(bookID)
		cartItem.Book = Book
		cartItems = append(cartItems, cartItem)
	}
	return cartItems, nil
}

func UpdateCartItem(bookCount int, bookID, cartID string) error {
	cartItem, _ := GetCartItemByBookIDAndCartID(bookID, cartID)
	cartItem.Count = int64(bookCount)
	Query := "UPDATE cart_items SET count = ? , amount = ? WHERE id = ?"
	_, err := utils.Db.Exec(Query, bookCount, cartItem.GetAmount(), cartItem.CartItemID)
	return err
}

func DeleteCartItemByCartID(cartID string) error {
	Query := "DELETE FROM cart_items WHERE cart_id = ?"
	_, err := utils.Db.Exec(Query, cartID)
	return err
}

func DeleteCartItemByCartIDAndCartItemID(cartID string, CartItemID int) error {
	Query := "DELETE FROM cart_items WHERE cart_id = ? AND id = ?"
	_, err := utils.Db.Exec(Query, cartID, CartItemID)
	return err
}
