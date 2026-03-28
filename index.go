package main

import "fmt"

// type orderStatus int

// const (
// 	pending orderStatus = iota
// 	processing
// 	completed
// )

type orderStatus string

const (
	pending    orderStatus = "pending"
	completed  orderStatus = "completed"
	processing orderStatus = "processing"
)

func statusPrint(status orderStatus) {
	fmt.Println(`The order status is:`, status)
}
func main() {
	statusPrint(pending)
}
