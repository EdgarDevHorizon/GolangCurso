package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("Hello, im am edgar and this is my first import programming")
	resp, err := http.Get("https://www.google.com/search?q=golang")
	if err != nil {
		fmt.Printf("Error: %s\n", err)
		return
	}
	defer resp.Body.Close()

	fmt.Println("Response Status:", resp.Status)
}
