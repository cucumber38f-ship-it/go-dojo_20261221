package main

import (
	"flag"
	"fmt"
	"log"
	"net/url"
)

func main() {

	// 受け取るコマンドライン引数を指定する
	pq := flag.String("q", "夜空&月", "検索語を設定")

	endpoint, err := url.Parse("https://api.artic.edu/api/v1/artworks/search?limit=3")
	if err != nil {
		log.Fatal(err)
	}

	query := endpoint.Query()
	query.Set("q", *pq)
	endpoint.RawQuery = query.Encode()

	fmt.Println(endpoint)
	fmt.Println("検索語: ", endpoint.Query().Get("q"))
}
