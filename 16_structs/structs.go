package main

import (
	"fmt"
	"time"
)

// order struct
type Order struct {
	id    int
	amount float64
	status string
	// Items []string
	createdAt time.Time // nanosecond precision
}
func newOrder(id int, amount float64, status string) *Order {
	// initial setup for library
	order :=  Order{
		id:        id,
		amount:    amount,
		status:    status,
	}
	return &order
}
// reciever type
// it should be a pointer receiver
// struct dereferencing automatically
func (o *Order) changeStatus(status string) {
	o.status = status
}
func main(){
	myOrder := newOrder(5, 15.3, "pending")
	fmt.Println(myOrder.amount)
	fmt.Println(myOrder.status)
	// order := Order{
	// 	id:        25,
	// 	amount:    100.0,
	// 	status:    "pending", 
	// 	createdAt: time.Now(),
	// }
	// order.changeStatus("paid")
	// fmt.Println(order)
}