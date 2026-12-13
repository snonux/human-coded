// easy
package main

import "fmt"

func main() {
	da := NewDynamicArray(2)
	da.Pushback(1)
	da.Pushback(2)
	da.Pushback(3)

	fmt.Printf("Value at 0: %d\n", da.Get(0))
	fmt.Printf("Size: %d, Capacity: %d\n", da.GetSize(), da.GetCapacity())
}
