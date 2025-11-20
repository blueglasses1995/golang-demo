package main

import (
	"fmt"
	"sync"
	"time"
)

// 基本的なゴルーチン
func sayHello(name string) {
	for i := 0; i < 3; i++ {
		fmt.Printf("Hello, %s! (%d)\n", name, i)
		time.Sleep(100 * time.Millisecond)
	}
}

// WaitGroupを使った同期
func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(time.Second)
	fmt.Printf("Worker %d done\n", id)
}

// 並行計算
func sum(numbers []int, result chan<- int) {
	sum := 0
	for _, n := range numbers {
		sum += n
	}
	result <- sum
}

// カウンター（データ競合の例）
type Counter struct {
	mu    sync.Mutex
	count int
}

func (c *Counter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

func main() {
	fmt.Println("=== 基本的なゴルーチン ===")
	go sayHello("Alice")
	go sayHello("Bob")
	time.Sleep(500 * time.Millisecond)

	fmt.Println("\n=== WaitGroupで待機 ===")
	var wg sync.WaitGroup
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go worker(i, &wg)
	}
	wg.Wait()
	fmt.Println("All workers done")

	fmt.Println("\n=== 並行計算 ===")
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	mid := len(numbers) / 2

	resultChan := make(chan int, 2)
	go sum(numbers[:mid], resultChan)
	go sum(numbers[mid:], resultChan)

	sum1, sum2 := <-resultChan, <-resultChan
	total := sum1 + sum2
	fmt.Printf("Total sum: %d\n", total)

	fmt.Println("\n=== Mutexでデータ競合を防ぐ ===")
	counter := &Counter{}
	var wg2 sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			counter.Increment()
		}()
	}

	wg2.Wait()
	fmt.Printf("Counter: %d\n", counter.Value())

	fmt.Println("\n=== クロージャとゴルーチン ===")
	for i := 1; i <= 3; i++ {
		i := i // ループ変数をキャプチャ
		go func() {
			fmt.Printf("Goroutine %d\n", i)
		}()
	}
	time.Sleep(100 * time.Millisecond)
}
