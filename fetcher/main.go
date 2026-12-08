package main

import (
	"fmt"
	"log"
	"sync"
)

func main() {
	urls := [5]string{"url1", "url2", "url3", "url4", "url5"}

	fmt.Println("===============Fetch With WaitGroup===============")
	fetchManyWg(urls[:])
	fmt.Println("===============Fetch With channel===============")
	fetchManyCh(urls[:])
}

func fetchManyWg(urls []string) {
	var wg sync.WaitGroup

	for _, url := range urls {
		wg.Go(func() {
			result := WebFetcher(url)
			log.Println(result)
		})
	}

	wg.Wait()
}

func fetchManyCh(urls []string) {
	ch := make(chan string)

	for i, url := range urls {
		go func() {
			ch <- WebFetcher(url)

			if i == len(urls)-1 {
				close(ch)
			}
		}()
	}

	for res := range ch {
		log.Println(res)
	}
}
