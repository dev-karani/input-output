package main

import "fmt"

var url = "hhtsp//pac.com"

// func calculateTax(price float32) (float32, float32) {
// 	return price * 0.09, price * 0.02
// }

// func calculateTaxWithName(price float32) (stateTax float32, cityTax float32) {
// 	stateTax = price * 0.09
// 	cityTax = price * 0.02
// 	return 

// }

func birthDay(pointerAge *int){
	*pointerAge ++
	fmt.Println(pointerAge)
}
func main() {
	// stateTax, cityTax := calculateTaxWithName(100)
	// fmt.Println  (stateTax, cityTax)
	defer fmt.Println("Done!")
	age := 22
	birthDay(&age)
	fmt.Println(&age)
	fmt.Println(age)
	
	// var message string ="hello from go"
	// var price float32 = 34.
	// maxSpeed := 42
	// print(message, price, maxSpeed, url)
	// PrintData()
}