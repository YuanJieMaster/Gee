package gee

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
	//s := "gopher"
	//fmt.Printf("Hello and welcome, %s!\n", s)
	//log.Fatal(http.ListenAndServe(":8000", Engine{Name: "first"}))
}

type HandlerFunc func(w http.ResponseWriter, r *http.Request)

type Engine struct {
	Name   string
	router map[string]HandlerFunc // 路由表
}

func New() *Engine {
	return &Engine{
		Name:   "second",
		router: make(map[string]HandlerFunc),
	}
}

func (e *Engine) Run(addr string) {
	log.Println("Engine-" + e.Name + " runs")
	log.Fatal(http.ListenAndServe(addr, e))
}

func (e *Engine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	method := r.Method
	handler := e.router[method+"-"+path]
	// 解决路由表中查不到的情况
	if handler == nil {
		fmt.Println("404 Not Found")
	} else {
		handler(w, r)
	}
}

// 注册 GET 路由方法
func (e *Engine) GET(pattern string, handlerFunc HandlerFunc) {
	e.RESTfulRegister("GET", pattern, handlerFunc)
}

// 注册 POST 路由方法
func (e *Engine) POST(pattern string, handlerFunc HandlerFunc) {
	e.RESTfulRegister("POST", pattern, handlerFunc)
}

func (e *Engine) RESTfulRegister(method string, pattern string, handlerFunc HandlerFunc) {
	rest_addr := method + "-" + pattern
	e.router[rest_addr] = handlerFunc
}

//TIP See GoLand help at <a href="https://www.jetbrains.com/help/go/">jetbrains.com/help/go/</a>.
// Also, you can try interactive lessons for GoLand by selecting 'Help | Learn IDE Features' from the main menu.
