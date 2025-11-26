package main

import (
	"fmt"
	"net/http"
)

func main() {

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			fmt.Println("Amar Vaish")
		} else {
			fmt.Println("Request Method not allowed.")
		}
	})

	err := http.ListenAndServe(":5000", nil)
	if err != nil {
		fmt.Println("Server Not Started, Message", err.Error())
	} else {
		fmt.Println("Sever is running.")
	}
}
