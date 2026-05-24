package main

import (
	"fmt"
	"gee"
	"net/http"
)

func main() {
	e := gee.New()
	e.GET("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("GET request to /")
	})

	e.POST("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("POST request to /")
		r.ParseForm()
		for k, v := range r.PostForm {
			fmt.Fprintf(w, "PostForm[%q]:%q\n", k, v)
		}
	})

	e.Run(":8000")
}
