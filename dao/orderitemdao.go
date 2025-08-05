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

func GetOrderItemByOrderID(orderID string) ([]*model.OrderItem, error) {
	Query := "SELECT id, count ,amount, title, author, price, img_Path, order_id FROM order_items WHERE order_id = ?"
	rows, err := utils.Db.Query(Query, orderID)
	if err != nil {
		return nil, err
	}
	var orderItems []*model.OrderItem
	for rows.Next() {
		orderItem := &model.OrderItem{}
		_ = rows.Scan(&orderItem.OrderItemID, &orderItem.Count, &orderItem.Amount, &orderItem.Title, &orderItem.Author, &orderItem.Price, &orderItem.ImgPath, &orderItem.OrderID)
		orderItems = append(orderItems, orderItem)
	}
	return orderItems, nil
}
