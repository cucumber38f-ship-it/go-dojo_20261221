package main

import (
	"fmt"
	"os"
	"os/signal"
	"time"
)

func main() {
	interrupt := make(chan os.Signal, 1)
	// Ctrl + Cを受け取って、 chan interruptに送る
	signal.Notify(interrupt, os.Interrupt)
	defer signal.Stop(interrupt)

	timer := time.After(3 * time.Second)

	fmt.Println("3秒以内に Ctrl + C を押してみてください")
	select {
	case <-interrupt:
		fmt.Println("手動終了")
	case <-timer:
		fmt.Println("自動終了")
	}
}
