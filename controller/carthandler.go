package controller

import (
	"BookCity2/dao"
	"BookCity2/model"
	"BookCity2/utils"
	"html/template"
	"net/http"
	"strconv"
)

func AddBookToCart(w http.ResponseWriter, r *http.Request) {
	flag, _ := dao.IsLogin(r)
	if flag {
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
				cart.TotalCount = cart.GetTotalCount()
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
			cart.TotalCount = cart.GetTotalCount()
			_ = dao.AddCart(cart)
		}
		_, _ = w.Write([]byte("刚刚将" + book.Title + "加入到了购物车，当前购物车总值为" + strconv.FormatFloat(cart.GetTotalAmount(), 'f', 2, 64) + "元,共计" + strconv.FormatInt(cart.TotalCount, 10) + "件商品"))
	} else {
		_, _ = w.Write([]byte("请先登录"))
	}
}

func GetCart(w http.ResponseWriter, r *http.Request) {
	flag, session := dao.IsLogin(r)
	if flag {
		userID := session.UserID
		cart, _ := dao.GetCartByUserID(userID)
		if cart != nil {
			cart.UserName = session.Username
			t := template.Must(template.ParseFiles("views/pages/cart/cart.html"))
			_ = t.Execute(w, cart)
		} else {
			TempCart := &model.Cart{
				UserID:   userID,
				UserName: session.Username,
			}
			t := template.Must(template.ParseFiles("views/pages/cart/cart.html"))
			_ = t.Execute(w, TempCart)
		}
	} else {
		http.Redirect(w, r, "/pages/user/login.html", http.StatusFound)
	}
}

func DeleteCart(w http.ResponseWriter, r *http.Request) {
	cartID := r.FormValue("CartID")
	_ = dao.DeleteCartByCartID(cartID)
	GetCart(w, r)
}

func DeleteCartItem(w http.ResponseWriter, r *http.Request) {
	cartID := r.FormValue("CartID")
	cartItemIDStr := r.FormValue("CartItemID")
	cartItemID, _ := strconv.Atoi(cartItemIDStr)
	_ = dao.DeleteCartItemByCartIDAndCartItemID(cartID, cartItemID)
	Cart, _ := dao.GetCartByCartID(cartID)
	_ = dao.UpdateCart(Cart)
	GetCart(w, r)
}

func UpdateCartItem(w http.ResponseWriter, r *http.Request) {
	CartID := r.FormValue("CartID")
	CartItemIDStr := r.FormValue("CartItemID")
	CartItemID, _ := strconv.Atoi(CartItemIDStr)
	BookCountStr := r.FormValue("Count")
	BookCount, _ := strconv.Atoi(BookCountStr)
	BookIDStr := r.FormValue("BookID")
	Stock, _ := strconv.Atoi(r.FormValue("Stock"))
	if BookCount <= 0 {
		_ = dao.DeleteCartItemByCartIDAndCartItemID(CartID, CartItemID)
	} else {
		if BookCount > Stock {
			BookCount = Stock
		}
		_ = dao.UpdateCartItem(BookCount, BookIDStr, CartID)
	}
	cart, _ := dao.GetCartByCartID(CartID)
	_ = dao.UpdateCart(cart)
	GetCart(w, r)
	return
}
