package main

import (
	"fmt"

	"sorting/heap"
	"sorting/insert"
	"sorting/merge"
	"sorting/quick"
)

func main() {
	arr := []int{9, 23, 1, 3, 4, 8, 1, 9, -4, 199, 17, 100}

	fmt.Println(merge.Sort(arr))
	fmt.Println(quick.Sort(arr))
	fmt.Println(heap.Sort(arr))
	fmt.Println(insert.Sort(arr))
}
