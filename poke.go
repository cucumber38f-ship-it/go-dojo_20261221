package main

import (
	"context"
	"encoding/json"

	// コマンドライン引数を取得する
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

//
// {
// 	name: "xxxxx",
//  stats: {
// 		base_stat: 0,
//		stats: {
//			name: "xxxx"
//		}
//	}
// }
//
//

type pokemon struct {
	Name  string `json:"name"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
}

type result struct {
	query string
	data  pokemon
	err   error
}

func poke() {
	timeout := flag.Duration("timeout", 5*time.Second, "全体の制限時間")
	flag.Parse()

	names := flag.Args()
	if len(names) == 0 {
		names = []string{"pikachu", "eevee", "snorlax"}
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	results := make(chan result)
	for _, name := range names {
		go func(name string) {
			data, err := fetchPokemon(ctx, name)
			select {
			case results <- result{
				query: name,
				data:  data,
				err:   err,
			}:
			case <-ctx.Done():
			}
		}(name)
	}

	for remaining := len(names); remaining > 0; remaining-- {
		select {
		case answer := <-results:
			if answer.err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", answer.query, answer.err)
				continue
			}
			for _, stat := range answer.data.Stats {
				if stat.Stat.Name == "speed" {
					fmt.Printf("%s: Speed %d\n", answer.data.Name, stat.BaseStat)
				}
			}
		case <-ctx.Done():
			fmt.Fprintf(os.Stderr, "終了(未受信 %d 件): %v\n", remaining, ctx.Err())
			return
		}
	}

}

func fetchPokemon(ctx context.Context, name string) (pokemon, error) {
	var data pokemon
	endpoint := "https://pokeapi.co/api/v2/pokemon/" + url.PathEscape(strings.ToLower(name))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return data, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return data, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return data, fmt.Errorf("HTTP %s", resp.Status)
	}
	err = json.NewDecoder(resp.Body).Decode(&data)
	return data, err
}
