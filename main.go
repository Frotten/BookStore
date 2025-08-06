package main

import (
	"BookCity2/controller"
	"net/http"
)

func main() {
	//http.HandleFunc("/AddBooks", controller.AddBooks)
	//http.HandleFunc("/GetBooks", controller.GetBooks)
	http.HandleFunc("/Home", controller.GetPageBookByPrice)
	http.HandleFunc("/login", controller.Login)
	http.HandleFunc("/logout", controller.Logout)
	http.HandleFunc("/register", controller.Register)
	http.HandleFunc("/GetPageBooks", controller.GetPageBooks)
	http.HandleFunc("/GetPageBookByPrice", controller.GetPageBookByPrice)
	http.HandleFunc("/DeleteBook", controller.DeleteBook)
	http.HandleFunc("/UpdateBookPage", controller.UpdateBookPage)
	http.HandleFunc("/UpdateBooks", controller.UpdateBook)
	http.HandleFunc("/CheckUsername", controller.CheckUsername)
	http.HandleFunc("/AddBookToCart", controller.AddBookToCart)
	http.HandleFunc("/GetCart", controller.GetCart)
	http.HandleFunc("/DeleteCart", controller.DeleteCart)
	http.HandleFunc("/DeleteCartItem", controller.DeleteCartItem)
	http.HandleFunc("/UpdateCartItem", controller.UpdateCartItem)
	http.HandleFunc("/CheckOut", controller.CheckOut)
	http.HandleFunc("/GetOrders", controller.GetOrders)
	http.HandleFunc("/getOrderInfo", controller.GetOrderInfo)
	http.HandleFunc("/MyOrders", controller.MyOrders)
	http.HandleFunc("/sendOrder", controller.SendOrder)
	http.HandleFunc("/takeOrder", controller.TakeOrder)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("views/static"))))
	http.Handle("/pages/", http.StripPrefix("/pages/", http.FileServer(http.Dir("views/pages"))))
	_ = http.ListenAndServe(":9090", nil)
}
