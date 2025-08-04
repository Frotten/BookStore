package model

type CartItem struct {
	CartItemID int64
	Book       *Book
	Count      int64
	Amount     float64
	CartID     string
}

func (c *CartItem) GetAmount() float64 {
	price := c.Book.Price
	return float64(c.Count) * price
}
