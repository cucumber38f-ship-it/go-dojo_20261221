package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	result := make(chan string)

	go func() {
		time.Sleep(300 * time.Millisecond)
		cancel()
	}()

	go func() {
		select {
		case <-time.After(time.Second):
			result <- "完了"
		case <-ctx.Done():
			result <- ctx.Err().Error()
		}
	}()

	fmt.Println(<-result)
}
