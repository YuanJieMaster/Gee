package main

import (
	"fmt"
	"log"
	"net/http"
)

//TIP To run your code, right-click the code and select <b>Run</b>. Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.

func main() {
	//TIP Press <shortcut actionId="ShowIntentionActions"/> when your caret is at the underlined or highlighted text
	// to see how GoLand suggests fixing it.
	s := "gopher"
	fmt.Printf("Hello and welcome, %s!\n", s)
	log.Fatal(http.ListenAndServe(":8000", engine{name: "first"}))
}

type engine struct {
	name string
}

func (e engine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Engine:" + e.name)
	path := r.URL.Path
	switch path {
	case "/":
		fmt.Fprintf(w, "index")
	case "/hello":
		for k, v := range r.Header {
			fmt.Fprintf(w, "Header[%s]:%s\n", k, v)
		}
	default:
		fmt.Fprintf(w, "Not Found:%s\n", path)
	}
}

//TIP See GoLand help at <a href="https://www.jetbrains.com/help/go/">jetbrains.com/help/go/</a>.
// Also, you can try interactive lessons for GoLand by selecting 'Help | Learn IDE Features' from the main menu.
