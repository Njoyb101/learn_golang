package main

import (
	"fmt"
)

func main() {
	var welcome string = "Welcome to Time management"
	fmt.Println(welcome)

	var ptr *int // Pointer to store integer  pointer '*'
	fmt.Println("Default pointer value =", ptr)

	myNumber := 20

	var myPtr = &myNumber  // here it holds the address of myNumber Variable reference = '&'
	fmt.Println("New Address Pointer = ", myPtr)        // returns the address
	fmt.Println("New Address Pointer Value = ", *myPtr) // returns the value the address holds = 20

	fmt.Println("Update Pointer not Variable")
	fmt.Println("===========================")
	*myPtr = *myPtr + 10
	fmt.Println("New Pointer Value, Address =(", *myPtr, ",", myPtr, ")") // ( 30 , 0x18cea5c980d0 )
	fmt.Println("New Variable Value =", myNumber) // 30
	fmt.Println("===========================")
	fmt.Println("You update the Pointer --> You update the variable value but the Address remains same.")
	fmt.Println("--------------------------")

	fmt.Println("Update Variable not Pointer")
	fmt.Println("===========================")

	myNumber = myNumber + 15
	fmt.Println("New Variable Value =", myNumber) // 45
	fmt.Println("New Pointer Value =", *myPtr) //45
	fmt.Println("New Pointer Address =", myPtr) // 0x18cea5c980d0

	fmt.Println("===========================")
	fmt.Println("You update the Variable --> You update the pointr value but the Address remains same.")
	fmt.Println("--------------------------")

}
