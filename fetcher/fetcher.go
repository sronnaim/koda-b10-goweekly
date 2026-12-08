package main

import (
	"fmt"
	"math/rand"
	"time"
)

func WebFetcher(url string) string {
	time.Sleep(time.Duration(rand.Intn(int(time.Second))))
	return fmt.Sprintf("Fetched: %s", url)
}
