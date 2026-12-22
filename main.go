package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

type Todo struct {
	UserID    int    `json:"userId"`
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func downloadTodos(urls []string, ch chan<- Todo) {
	defer close(ch)

	for _, u := range urls {
		resp, err := http.Get(u)
		if err != nil {
			log.Printf("GET %s: %v", u, err)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			log.Printf("GET %s: %s", u, resp.Status)
			continue
		}

		var todo Todo
		err = json.NewDecoder(resp.Body).Decode(&todo)
		resp.Body.Close()
		if err != nil {
			log.Printf("decode %s: %v", u, err)
			continue
		}

		ch <- todo
	}
}

func main() {
	urls := []string{
		"https://jsonplaceholder.typicode.com/todos/1",
		"https://jsonplaceholder.typicode.com/todos/2",
		"https://jsonplaceholder.typicode.com/todos/3",
		"https://jsonplaceholder.typicode.com/todos/4",
		"https://jsonplaceholder.typicode.com/todos/5",
	}

	ch := make(chan Todo)
	go downloadTodos(urls, ch)

	i := 0
	for todo := range ch {
		b, err := json.MarshalIndent(todo, "", "	")
		if err != nil {
			log.Fatalf("marshal todo %d: %v", todo.ID, err)
		}

		filename := fmt.Sprintf("todo%d.json", i)
		if err := os.WriteFile(filename, b, 0600); err != nil {
			log.Fatalf("write %s: %v", filename, err)
		}
		i++
	}
}
