package dao

import (
	"BookCity2/model"
	"BookCity2/utils"
)

func AddOrderItem(orderItem *model.OrderItem) error {
	Query := "INSERT INTO order_items(count, amount, title, author, price, img_Path, order_id) VALUES (?,?,?,?,?,?,?)"
	_, err := utils.Db.Exec(Query, orderItem.Count, orderItem.Amount, orderItem.Title, orderItem.Author, orderItem.Price, orderItem.ImgPath, orderItem.OrderID)
	return err
}
