package main

import (
	"fmt"
	"math/rand"
	"time"
)

func WebFetcher(url string, ch chan<- string) {
	time.Sleep(time.Duration(rand.Intn(int(time.Second))))
	ch <- fmt.Sprintf("Fetched: %s", url)
}
