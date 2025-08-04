package dao

import (
	"BookCity2/model"
	"testing"
)

//func TestUser(t *testing.T) {
//	fmt.Println("测试开始:")
//}

//func TestCheckUsernameAndPassword(t *testing.T) {
//	TempUser, _ := CheckUsernameAndPassword("Frotten", "Frotten")
//	fmt.Println("TempUser:", TempUser)
//}
//
//func TestCheckUsername(t *testing.T) {
//	Checked, _ := CheckUsername("TestUser")
//	fmt.Println("Checked:", Checked)
//}
//
//func TestSaveUser(t *testing.T) {
//	err := SaveUser("TestUser", "TestPassword", "Test@Email")
//	fmt.Println("Have Error:", err)
//}

//func TestGetBooks(t *testing.T) {
//	fmt.Println("BooksFunction-Test")
//	t.Run("GetBooks", testGetBooks)
//	t.Run("AddBook", testAddBook)
//}

//func testGetBooks(t *testing.T) {
//	Books, _ := GetBooks()
//	for k, v := range Books {
//		fmt.Println("第", k+1, "本书:", v)
//	}
//}
//
//func testAddBook(t *testing.T) {
//	book := &model.Book{
//		Title:   "Test Book",
//		Author:  "Test Author",
//		Price:   10,
//		Sales:   100,
//		Stock:   1000,
//		ImgPath: "/static/img/Rhodes.jpg",
//	}
//	err := AddBook(book)
//	fmt.Println("err:", err)
//}

//	func TestSession(t *testing.T) {
//		t.Run("AddSession", testAddSession)
//		t.Run("DeleteSession", testDeleteSession)
//	}
//
//	func testAddSession(t *testing.T) {
//		sess := &model.Session{
//			SessionID: "123456789",
//			Username:  "TestSession",
//			UserID:    8,
//		}
//		_ = AddSession(sess)
//	}
//
//	func testDeleteSession(t *testing.T) {
//		err := DeleteSession("123456789")
//		if err != nil {
//			t.Errorf("Failed to delete session: %v", err)
//		} else {
//			t.Logf("Session deleted successfully")
//		}
//	}
func TestCart(t *testing.T) {
	t.Run("AddCart", testAddCart)
}

func testAddCart(t *testing.T) {
	book := &model.Book{
		ID:    2,
		Price: 23.00,
	}
	book2 := &model.Book{
		ID:    3,
		Price: 44.50,
	}
	var cartItems []*model.CartItem
	cartItem := &model.CartItem{
		Book:   book,
		Count:  10,
		CartID: "123456789",
	}
	cartItems = append(cartItems, cartItem)
	cartItem2 := &model.CartItem{
		Book:   book2,
		Count:  10,
		CartID: "123456789",
	}
	cartItems = append(cartItems, cartItem2)
	cart := &model.Cart{
		CartID:    "123456789",
		CartItems: cartItems,
		UserID:    3,
	}
	_ = AddCart(cart)
}
