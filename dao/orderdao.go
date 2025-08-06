package dao

import (
	"BookCity2/model"
	"BookCity2/utils"
)

func AddOrder(order *model.Order) error {
	Query := "INSERT INTO orders(id, created, total_count, total_amount, state, user_id) VALUES (?,?,?,?,?,?)"
	_, err := utils.Db.Exec(Query, order.OrderID, order.Created, order.TotalCount, order.TotalAmount, order.Status, order.UserID)
	return err
}

func GetOrders() ([]*model.Order, error) {
	Query := "SELECT id, created, total_count, total_amount, state, user_id FROM orders"
	rows, err := utils.Db.Query(Query)
	if err != nil {
		return nil, err
	}
	var orders []*model.Order
	for rows.Next() {
		order := &model.Order{}
		_ = rows.Scan(&order.OrderID, &order.Created, &order.TotalCount, &order.TotalAmount, &order.Status, &order.UserID)
		orders = append(orders, order)
	}
	return orders, nil
}

func MyOrders(userID int) ([]*model.Order, error) {
	Query := "SELECT id, created, total_count, total_amount, state, user_id FROM orders WHERE user_id = ?"
	rows, err := utils.Db.Query(Query, userID)
	if err != nil {
		return nil, err
	}
	var orders []*model.Order
	for rows.Next() {
		order := &model.Order{}
		_ = rows.Scan(&order.OrderID, &order.Created, &order.TotalCount, &order.TotalAmount, &order.Status, &order.UserID)
		orders = append(orders, order)
	}
	return orders, nil
}

func UpdateOrderState(OrderID string, status int64) error {
	Query := "UPDATE orders SET state = ? WHERE id = ?"
	_, err := utils.Db.Exec(Query, status, OrderID)
	return err
}
