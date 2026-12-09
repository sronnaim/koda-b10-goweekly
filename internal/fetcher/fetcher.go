package fetcher

import (
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"
)

func WebFetcher(url string, ch chan<- string) {
	time.Sleep(time.Duration(rand.Intn(int(time.Second))))
	ch <- fmt.Sprintf("Fetched: %s", url)
}

func FetchMany(urls []string) {
	var wg sync.WaitGroup
	ch := make(chan string)

	go func() {
		defer close(ch)

		for _, url := range urls {
			wg.Go(func() {
				WebFetcher(url, ch)
			})
		}

		wg.Wait()
	}()

	for result := range ch {
		log.Println(result)
	}
}
