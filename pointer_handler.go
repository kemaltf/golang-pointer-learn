package main

import "fmt"

// Handler dengan pointer - menerima reference
type PointerHandler func(*Request)

// Mini framework dengan pointer (reference)
func RunPointerServer(handler PointerHandler) {
	fmt.Println("\n=== SERVER DENGAN POINTER (REFERENCE) ===")
	
	// Framework bikin objek Request
	req := Request{
		Path:   "/home",
		Method: "GET",
		Count:  0,
	}
	
	fmt.Printf("Sebelum handler - Count: %d\n", req.Count)
	
	// Framework memanggil handler dengan POINTER (reference)
	handler(&req) // <- &req = alamat memori req
	
	fmt.Printf("Setelah handler - Count: %d\n", req.Count)
}

// Handler yang ditulis developer (menerima pointer)
func myPointerHandler(r *Request) {
	fmt.Printf("Handler menerima - Path: %s, Method: %s, Count: %d\n", r.Path, r.Method, r.Count)
	
	// Coba modifikasi count
	r.Count = 100
	fmt.Printf("Handler ubah count jadi: %d\n", r.Count)
}