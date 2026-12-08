package main

import "fmt"

func main() {
	urls := [5]string{"url1", "url2", "url3", "url4", "url5"}

	ch := make(chan string, len(urls))
	results := make([]string, 0, len(urls))

	for _, url := range urls {
		go func() {
			ch <- WebFetcher(url)
		}()
	}

	for i := range urls {
		results = append(results, <-ch)
		fmt.Println(results[i])
	}
}
