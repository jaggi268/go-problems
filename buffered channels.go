package main

import (
	"fmt"
	"sync"
)

func buffered() {
	jobs := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	job := make(chan int, 3)
	var wg sync.WaitGroup
	maxWorkers := 2
	for i := 1; i <= maxWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for jobValue := range job {
				fmt.Printf("Worker %d processing job %d\n", workerID, jobValue)
			}
		}(i)
	}
	for _, i := range jobs {
		job <- i
	}
	close(job)
	wg.Wait()
}
