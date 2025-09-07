package main

import "fmt"

func main() {
	fmt.Println("🔥 DEMO HANDLER: VALUE vs POINTER")
	fmt.Println("=================================")
	
	// Test 1: Handler dengan Value (Copy)
	RunValueServer(myValueHandler)
	
	// Test 2: Handler dengan Pointer (Reference)
	RunPointerServer(myPointerHandler)
	
	fmt.Println("\n📌 KESIMPULAN:")
	fmt.Println("- Value: Perubahan di handler TIDAK mempengaruhi data asli")
	fmt.Println("- Pointer: Perubahan di handler MEMPENGARUHI data asli")
}