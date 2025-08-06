package controller

import (
	"BookCity2/dao"
	"BookCity2/model"
	"BookCity2/utils"
	"html/template"
	"net/http"
	"time"
)

func CheckOut(w http.ResponseWriter, r *http.Request) {
	_, session := dao.IsLogin(r)
	userID := session.UserID
	cart, _ := dao.GetCartByUserID(userID)
	IDOfOrder := utils.CreateUUID()
	order := &model.Order{
		OrderID:     IDOfOrder,
		Created:     time.Now().Format("2006-01-02 15:04:05"),
		TotalCount:  cart.TotalCount,
		TotalAmount: cart.TotalAmount,
		Status:      0,
		UserID:      int64(userID),
	}
	_ = dao.AddOrder(order)
	cartItems := cart.CartItems
	for _, V := range cartItems {
		orderItem := &model.OrderItem{
			Count:   V.Count,
			Amount:  V.Amount,
			Price:   V.Book.Price,
			Title:   V.Book.Title,
			Author:  V.Book.Author,
			ImgPath: V.Book.ImgPath,
			OrderID: IDOfOrder,
		}
		_ = dao.AddOrderItem(orderItem)
		Book := V.Book
		Book.Sales += int(V.Count)
		Book.Stock -= int(V.Count)
		_ = dao.UpdateBook(Book)
	}
	_ = dao.DeleteCartByCartID(cart.CartID)
	session.Order = order
	t := template.Must(template.ParseFiles("views/pages/cart/checkout.html"))
	_ = t.Execute(w, session)
}

func GetOrders(w http.ResponseWriter, r *http.Request) {
	orders, _ := dao.GetOrders()
	t := template.Must(template.ParseFiles("views/pages/order/order_manager.html"))
	_ = t.Execute(w, orders)
}

func GetOrderInfo(w http.ResponseWriter, r *http.Request) {
	orderID := r.FormValue("orderId")
	orderItems, _ := dao.GetOrderItemByOrderID(orderID)
	t := template.Must(template.ParseFiles("views/pages/order/order_info.html"))
	_ = t.Execute(w, orderItems)
}

func MyOrders(w http.ResponseWriter, r *http.Request) {
	_, session := dao.IsLogin(r)
	userID := session.UserID
	orders, _ := dao.MyOrders(userID)
	session.Orders = orders
	t := template.Must(template.ParseFiles("views/pages/order/order.html"))
	_ = t.Execute(w, session)
}

func SendOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.FormValue("orderId")
	_ = dao.UpdateOrderState(orderID, 1)
	GetOrders(w, r)
}

func TakeOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.FormValue("orderId")
	_ = dao.UpdateOrderState(orderID, 2)
	MyOrders(w, r)
}
