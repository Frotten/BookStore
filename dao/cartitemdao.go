package dao

import (
	"BookCity2/model"
	"BookCity2/utils"
)

func AddCartItem(cartItem *model.CartItem) error {
	Query := "INSERT INTO cart_items (count, amount, book_id, cart_id) value(?, ?, ?, ?)"
	_, err := utils.Db.Exec(Query, cartItem.Count, cartItem.GetAmount(), cartItem.Book.ID, cartItem.CartID)
	return err
}

func GetCartItemByBookIDAndCartID(bookID, cartID string) (*model.CartItem, error) {
	Query := "SELECT id, count, amount, cart_id FROM cart_items WHERE book_id = ? AND cart_id = ?"
	cartItem := &model.CartItem{}
	err := utils.Db.QueryRow(Query, bookID, cartID).Scan(&cartItem.CartItemID, &cartItem.Count, &cartItem.Amount, &cartItem.CartID)
	if err != nil {
		return nil, err
	}
	return cartItem, nil
}

func GetCartItemByCartID(cartID string) ([]*model.CartItem, error) {
	Query := "SELECT id, count, amount, book_id FROM cart_items WHERE cart_id = ?"
	rows, err := utils.Db.Query(Query, cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cartItems []*model.CartItem
	for rows.Next() {
		cartItem := &model.CartItem{}
		err := rows.Scan(&cartItem.CartItemID, &cartItem.Count, &cartItem.Amount, &cartItem.CartID)
		if err != nil {
			return nil, err
		}
		cartItems = append(cartItems, cartItem)
	}
	return cartItems, nil
}
