package numprocessor

import "fmt"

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
