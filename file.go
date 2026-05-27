package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", mytask)
	fmt.Println("Server successfully started on http://localhost:8080")
	http.ListenAndServe(":8080", nil)

}
func mytask(w http.ResponseWriter, r *http.Request) {
	task := []string{
		"hello user, Welcome to my task",
		"i am learning docker",
		"i am mastering golang development",
		"deploying apps is fun",
	}
	for _, tasks := range task {
		fmt.Fprintln(w, tasks)
	}

}
