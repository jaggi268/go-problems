// You can edit this code!
// Click here and start typing.
package main

import (
	"fmt"
)

func unbuffred() {
	jobs := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	job := make(chan int)
	go func() {
		for i := range job {
			fmt.Println(i)
		}
	}()
	for _, i := range jobs {
		job <- i
	}
	close(job)
}
