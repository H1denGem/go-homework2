package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

//题目 ：编写一个程序，使用 sync.Mutex 来保护一个共享的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
//考察点 ： sync.Mutex 的使用、并发数据安全。
//题目 ：使用原子操作（ sync/atomic 包）实现一个无锁的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
//考察点 ：原子操作、并发数据安全。

type SafeCounter struct {
	sync.Mutex
	count uint
}

func (sc *SafeCounter) increaseByOne() {
	sc.Lock()
	defer sc.Unlock()

	sc.count += 1
}

type AtomicCounter struct {
	count atomic.Int64
}

func (ac *AtomicCounter) increaseByOne() {
	ac.count.Add(1)
}

func main() {

	sc := SafeCounter{
		Mutex: sync.Mutex{},
		count: 0,
	}

	ac := AtomicCounter{
		count: atomic.Int64{},
	}

	for i := 0; i < 100; i++ {
		go func() {
			ac.increaseByOne()
			fmt.Printf("goroutine: %d, atomic count: %d\n", i, ac.count.Load())
		}()
	}

	for i := 0; i < 100; i++ {
		go func() {
			sc.increaseByOne()
			fmt.Printf("goroutine: %d, safe count: %d\n", i, sc.count)
		}()
	}

	time.Sleep(time.Second * 1)

	fmt.Println("atomic count: ", ac.count.Load())
	fmt.Println("safe count: ", sc.count)
}
