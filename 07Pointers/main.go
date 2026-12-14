package main

import (
	"fmt"
)


/*

|Item    | Address  | Value    |
|--------|----------|----------|
|myNumber|0x000b2008|   20     |
|myPtr   |0x000b3009|0x000b2008|

myPtr = '0x000b2008'
*myPtr = Value at the address stored in the pointer
       = Value at '0x000b2008'
	   = 20
myNumber = 20

*/

func main() {
	var welcome string = "Welcome to Time management"
	fmt.Println(welcome)

	var ptr *int // Pointer to store integer  pointer '*'
	fmt.Println("Default pointer value =", ptr) // default value is <nil>

	myNumber := 20

	var myPtr = &myNumber  // here it holds the address of myNumber Variable reference = '&'
	fmt.Println("New Address Pointer = ", myPtr)        // returns the address of myNumber
	fmt.Println("New Address Pointer Value = ", *myPtr) // returns the value the address holds = 20 ( Value at address )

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
