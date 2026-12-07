package main

import (
	"fmt"
	"math"
)

func main() {
	numsSlices := [8][]int64{
		(nil),
		{},
		{1, 2, 3, 4, 5},
		{-3, -1, 0, 1, 3},
		{42},
		{7, 7, 7, 7},
		{1000, -250, 3, 99999, -1},
		{math.MaxInt64, math.MinInt64, 0},
	}

	square := func(num int64) int64 {
		return num * num
	}

	for _, s := range numsSlices {
		func() {
			defer func() {
				if err := recover(); err != nil {
					fmt.Printf("Error processing nums: %s\n", err.(error).Error())
				}
			}()

			if err := ProcessNum(s, square); err != nil {
				fmt.Printf("Error processing nums: %s\n", err.Error())
			}
		}()
	}
}

func ProcessNum(nums []int64, cb func(int64) int64) error {
	if nums == nil || cb == nil {
		return fmt.Errorf("no data provided")
	}

	if len(nums) <= 0 {
		panic(fmt.Errorf("empty list provided"))
	}

	processed := make([]int64, 0, len(nums))

	for _, i := range nums {
		processed = append(processed, cb(i))
	}

	fmt.Println(processed)

	return nil
}
