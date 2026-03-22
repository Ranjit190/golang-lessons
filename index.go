package main

import "fmt"

type PaymentGateway interface {
	pay(amount float32)
}
type Payment struct {
	gateWay PaymentGateway
}

func (p Payment) paymentReceive() {
	fmt.Println("Payment received")
	p.gateWay.pay(100.0)
}

type RazerPay struct{}

func (r RazerPay) pay(amount float32) {
	fmt.Println("Payment of ", amount, " is done using RazerPay")
}

type PayPal struct{}

func (p PayPal) pay(amount float32) {
	fmt.Println("Payment of ", amount, " is done using PayPal")
}

func main() {
	pay := Payment{
		gateWay: RazerPay{},
	}

	pay1 := Payment{
		gateWay: PayPal{},
	}

	pay.paymentReceive()

	pay1.paymentReceive()
}
