package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	ch := make(chan []int)
	ch2 := make(chan []int)
	go func() {
		defer close(ch)
		slice := make([]int, 0 , 10)
		for i := 0; i < 10; i++ {
			slice = append(slice,  rand.IntN(101))
		}
		ch <- slice
	}()

	go func(){
		defer close(ch2)

		nums := <-ch

		sqr := make([]int, 0, len(nums))

		for _, num := range nums{
			sqr = append(sqr, num * num)
		}
		ch2 <- sqr
	}()
		result := <-ch2

	fmt.Println(result)
}