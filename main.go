package main

import "fmt"

func greet(name string, messages chan string) {
	messages <- "こんにちは、" + name + "！"
}

func main() {
	messages := make(chan string)
	names := []string{"gopher", "unneko", "satoshi"}

	for _, name := range names {
		go greet(name, messages)
	}

	for i := range names {
		fmt.Printf("%d回目: %s\n", i+1, <-messages)
	}
}
