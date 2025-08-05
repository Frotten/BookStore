package dao

import (
	"BookCity2/model"
	"BookCity2/utils"
)

func AddCart(cart *model.Cart) error {
	Query := "INSERT INTO cart (id, total_count, total_amount, user_id) VALUES (?, ?, ?, ?)"
	_, err := utils.Db.Exec(Query, cart.CartID, cart.GetTotalCount(), cart.GetTotalAmount(), cart.UserID)
	if err != nil {
		return err
	}
	cartItem := cart.CartItems
	for _, item := range cartItem {
		_ = AddCartItem(item)
	}
	return nil
}

func GetCartByUserID(userID int) (*model.Cart, error) {
	Query := "SELECT id, total_count, total_amount, user_id FROM cart WHERE user_id = ?"
	cart := &model.Cart{}
	err := utils.Db.QueryRow(Query, userID).Scan(&cart.CartID, &cart.TotalCount, &cart.TotalAmount, &cart.UserID)
	if err != nil {
		return nil, err
	}
	cartItems, _ := GetCartItemByCartID(cart.CartID)
	cart.CartItems = cartItems
	return cart, nil
}

func GetCartByCartID(CartID string) (*model.Cart, error) {
	Query := "SELECT id, total_count, total_amount, user_id FROM cart WHERE id = ?"
	cart := &model.Cart{}
	err := utils.Db.QueryRow(Query, CartID).Scan(&cart.CartID, &cart.TotalCount, &cart.TotalAmount, &cart.UserID)
	if err != nil {
		return nil, err
	}
	cartItems, _ := GetCartItemByCartID(cart.CartID)
	cart.CartItems = cartItems
	return cart, nil
}

func UpdateCart(cart *model.Cart) error {
	Query := "UPDATE cart SET total_count = ? , total_amount = ? WHERE id = ?"
	_, err := utils.Db.Exec(Query, cart.GetTotalCount(), cart.GetTotalAmount(), cart.CartID)
	return err
}

func DeleteCartByCartID(cartID string) error {
	_ = DeleteCartItemByCartID(cartID)
	Query := "DELETE FROM cart WHERE id = ?"
	_, err := utils.Db.Exec(Query, cartID)
	return err
}
