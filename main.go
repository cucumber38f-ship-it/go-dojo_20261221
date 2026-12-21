package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	name := flag.String("name", "Go", "呼びかける名前")
	count := flag.Int("count", 1, "繰り返す回数")
	shout := flag.Bool("shout", true, "大文字を有効にする")
	flag.Parse()

	if *count < 1 {
		fmt.Fprintln(os.Stderr, "-count は 1以上にしてください")
		os.Exit(2)
	}

	var msg string
	for i := 0; i < *count; i++ {
		if *shout {
			msg = strings.ToUpper(*name)
		} else {
			msg = *name
		}
		fmt.Println(msg)
	}
}
