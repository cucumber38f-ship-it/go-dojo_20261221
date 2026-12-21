package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	wg.Add(2)
	stocks := make(chan string)

	storeList := []string{"A店", "B店"}

	for _, _store := range storeList {
		go func(store string) {
			defer wg.Done()
			if _store == "A店" {
				time.Sleep(200 * time.Millisecond)
				stocks <- _store + ": 在庫あり"
			} else {
				time.Sleep(700 * time.Millisecond)
				stocks <- _store + ": 在庫なし"
			}
		}(_store)
	}

	go func() {
		wg.Wait()
		close(stocks)
	}()

	deadline := time.After(500 * time.Millisecond)

	for {
		select {
		case stock, ok := <-stocks:
			if !ok {
				fmt.Println("全件取得")
				return
			}
			fmt.Println(stock)

		case <-deadline:
			fmt.Println("時間切れ")
			return
		}
	}

}
