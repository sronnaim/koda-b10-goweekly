package main

import (
	"fmt"
	"sync"
)

func main() {
	urls := [5]string{"url1", "url2", "url3", "url4", "url5"}

	fmt.Println("===============Fetch With channel===============")
	fetchMany(urls[:])
}

func fetchMany(urls []string) {
	var wg sync.WaitGroup
	ch := make(chan string)

	go func() {
		for _, url := range urls {
			wg.Go(func() {
				WebFetcher(url, ch)
			})
		}

		wg.Wait()
		close(ch)
	}()

	for result := range ch {
		fmt.Println(result)
	}
}
