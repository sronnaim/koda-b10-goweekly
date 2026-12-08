package fetcher

import "fmt"

func HandleFetch() {
	urls := [5]string{"url1", "url2", "url3", "url4", "url5"}

	fmt.Println("===============Fetch With channel===============")
	FetchMany(urls[:])
}
