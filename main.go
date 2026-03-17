package main

import (
	"fmt"
	"net/http"
)

// благодаря первому параменту пишем что-либо на странице
// второй параметр - передача данных

func home_page(w http.ResponseWriter, r *http.Request) { // обработка начальной страницы
	fmt.Fprintf(w, "Welcome! It is my project")
}

func events_page(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "where will be your events")
}

func handle_request() {
	http.HandleFunc("/", home_page) // отслеживание главной страницы
	http.HandleFunc("/events/", events_page)
	http.ListenAndServe(":8080", nil) //слушаем порт и передаем настройки сервера (передаем настройки сервера по умолчанию)
}

func main() {
	handle_request()

}
