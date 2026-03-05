package main

import (
	"fmt"
	"sync"
	"time"
)

//题目 ：编写一个程序，使用 go 关键字启动两个协程，一个协程打印从1到10的奇数，另一个协程打印从2到10的偶数。
//考察点 ： go 关键字的使用、协程的并发执行。

func printOdd() {
	odds := []int{1, 3, 5, 7, 9}
	for _, odd := range odds {
		fmt.Println(odd)
	}
}

func printEven() {
	evens := []int{2, 4, 6, 8, 10}
	for _, even := range evens {
		fmt.Println(even)
	}
}

// 题目 ：设计一个任务调度器，接收一组任务（可以用函数表示），并使用协程并发执行这些任务，同时统计每个任务的执行时间。
// 考察点 ：协程原理、并发任务调度。
func taskScheduler(tasks []func()) {
	for _, task := range tasks {
		go task()
	}
}

func task(waitsecond int, wg *sync.WaitGroup) func() {
	return func() {
		start := time.Now()

		time.Sleep(time.Second * time.Duration(waitsecond))
		fmt.Println("task done, wait second: ", waitsecond)

		fmt.Println("task cost: ", time.Since(start))
		wg.Done()
	}
}

func main() {
	go printOdd()
	go printEven()
	time.Sleep(time.Second * 1)

	fmt.Println("====================")

	wg := sync.WaitGroup{}
	wg.Add(3)

	tasks := []func(){task(1, &wg), task(2, &wg), task(3, &wg)}
	taskScheduler(tasks)

	wg.Wait()
}
