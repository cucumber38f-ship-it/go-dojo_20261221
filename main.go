package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	messages := make(chan string)

	robots := []struct {
		name  string
		delay time.Duration
	}{
		{"ロボットA", 200 * time.Millisecond},
		{"ロボットB", 900 * time.Millisecond},
	}

	var wg sync.WaitGroup
	wg.Add(len(robots))

	for _, robot := range robots {
		go func(name string, delay time.Duration) {
			defer wg.Done()

			select {
			case <-time.After(delay):
			case <-ctx.Done():
				fmt.Println(name + ": 探索中止")
				return
			}

			select {
			case messages <- name + ": 鉱石を発見":
			case <-ctx.Done():
				fmt.Println(name + ": 探索中止")
			}
		}(robot.name, robot.delay)
	}

	fmt.Println(<-messages)
	cancel()
	wg.Wait()
}
