package main

import (
	"fmt"
	"time"
)

type Customer struct {
	name  string
	phone string
}
type order struct {
	id        string
	amount    float64
	status    string
	createdAt time.Time
	customer  Customer
}

func (o *order) statusAdd(status string) {
	o.status = status
}
func (o order) getAmount() float64 {
	return o.amount
}
func main() {

	// myOrder := order{
	// 	id:        "12345",
	// 	amount:    30.56,
	// 	status:    "pending",
	// 	createdAt: time.Now(),
	// }
	newCustomer := Customer{
		name:  "John Doe",
		phone: "1234567890",
	}
	myOrder2 := order{
		id:        "5",
		amount:    40.56,
		status:    "completed",
		createdAt: time.Now(),
		customer:  newCustomer,
	}
	// st := []order{
	// 	myOrder, myOrder2}

	// fmt.Println("My order", st)
	// fmt.Println("My order", myOrder.createdAt)
	fmt.Println("My order print", myOrder2)

	myOrder2.statusAdd("Confirmed")
	fmt.Println("My order print", myOrder2)

	fmt.Println("My order amount", myOrder2.getAmount())
}
