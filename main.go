package main

import (
	"fmt"
	"time"
)

func main() {
	// 経過時間を測るために、開始時刻を記録する
	start := time.Now()

	// 300msごとに合図を出すタイマーを作る
	ticker := time.NewTicker(300 * time.Millisecond)
	defer ticker.Stop()
	timer := time.NewTimer(time.Second)
	defer timer.Stop()

	for i := 0; i < 5; i++ {
		select {
		case <-ticker.C:
			elapsed := time.Since(start).Round(time.Millisecond)
			fmt.Printf("%d回目: %s 経過\n", i, elapsed)
		case <-timer.C:
			fmt.Println("完了")
			return
		}
	}

}
