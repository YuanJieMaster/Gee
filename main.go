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
	//http.HandleFunc("/", indexHandler)
	http.Handle("/", handler{name: "index"})
	log.Fatal(http.ListenAndServe(":8000", nil))
}

type handler struct {
	name string
}

func (h handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Handler:" + h.name)
	for k, v := range r.Header {
		fmt.Fprintf(w, "Header[%s]:%s\n", k, v)
	}
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("index")
}

//TIP See GoLand help at <a href="https://www.jetbrains.com/help/go/">jetbrains.com/help/go/</a>.
// Also, you can try interactive lessons for GoLand by selecting 'Help | Learn IDE Features' from the main menu.
