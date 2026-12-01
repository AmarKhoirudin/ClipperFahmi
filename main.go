package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081" // Ganti dengan port alokasi dari panel jika berbeda
	}

	http.Handle("/", http.FileServer(http.Dir(".")))
	fmt.Println("Server Go berjalan di port " + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
