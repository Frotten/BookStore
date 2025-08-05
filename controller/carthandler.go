package controller

import (
	"BookCity2/dao"
	"BookCity2/model"
	"BookCity2/utils"
	"net/http"
	"strconv"
)

func AddBookToCart(w http.ResponseWriter, r *http.Request) {
	bookId := r.FormValue("bookId")
	bookid, _ := strconv.Atoi(bookId)
	book, _ := dao.GetBookById(bookid)
	_, session := dao.IsLogin(r)
	userID := session.UserID
	cart, _ := dao.GetCartByUserID(userID)
	if cart != nil {
		cartItem, _ := dao.GetCartItemByBookIDAndCartID(bookId, cart.CartID)
		if cartItem != nil {
			cartItem.Count += 1
			cartItem.Amount = cartItem.GetAmount() //问题所在
			for i, item := range cart.CartItems {
				if item.Book.ID == cartItem.Book.ID {
					cart.CartItems[i] = cartItem
					break
				}
			}
			_ = dao.UpdateCartItem(int(cartItem.Count), bookId, cart.CartID)
		} else {
			cartItem := &model.CartItem{
				Book:   book,
				Count:  1,
				CartID: cart.CartID,
			}
			cart.CartItems = append(cart.CartItems, cartItem)
			_ = dao.AddCartItem(cartItem)
		}
		_ = dao.UpdateCart(cart)
	} else {
		cartID := utils.CreateUUID()
		cart = &model.Cart{
			CartID: cartID,
			UserID: userID,
		}
		var cartItems []*model.CartItem
		cartItem := &model.CartItem{
			Book:   book,
			Count:  1,
			CartID: cartID,
		}
		cartItems = append(cartItems, cartItem)
		cart.CartItems = cartItems
		_ = dao.AddCart(cart)
	}
}
