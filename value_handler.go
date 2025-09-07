package main

import "fmt"

// Handler tanpa pointer - menerima value (copy)
type ValueHandler func(Request)

type Request struct {
	Path   string
	Method string
	Count  int // untuk demo modifikasi
}

// Mini framework dengan value (copy)
func RunValueServer(handler ValueHandler) {
	fmt.Println("=== SERVER DENGAN VALUE (COPY) ===")
	
	// Framework bikin objek Request
	req := Request{
		Path:   "/home",
		Method: "GET",
		Count:  0,
	}
	
	fmt.Printf("Sebelum handler - Count: %d\n", req.Count)
	
	// Framework memanggil handler dengan VALUE (copy)
	handler(req) // <- req dikopi, bukan reference
	
	fmt.Printf("Setelah handler - Count: %d\n", req.Count)
}

// Handler yang ditulis developer (menerima copy)
func myValueHandler(r Request) {
	fmt.Printf("Handler menerima - Path: %s, Method: %s, Count: %d\n", r.Path, r.Method, r.Count)
	
	// Coba modifikasi count
	r.Count = 100
	fmt.Printf("Handler ubah count jadi: %d\n", r.Count)
}