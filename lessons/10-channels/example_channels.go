package main

import (
	"fmt"
	"time"
)

// 基本的なチャネル
func basicChannel() {
	messages := make(chan string)

	go func() {
		messages <- "Hello from goroutine"
	}()

	msg := <-messages
	fmt.Println(msg)
}

// バッファ付きチャネル
func bufferedChannel() {
	messages := make(chan string, 2)
	messages <- "buffered"
	messages <- "channel"
	fmt.Println(<-messages)
	fmt.Println(<-messages)
}

// チャネルの同期
func worker(done chan bool) {
	fmt.Println("working...")
	time.Sleep(time.Second)
	fmt.Println("done")
	done <- true
}

// チャネルの方向性
func ping(pings chan<- string, msg string) {
	pings <- msg
}

func pong(pings <-chan string, pongs chan<- string) {
	msg := <-pings
	pongs <- msg
}

// selectステートメント
func selectExample() {
	c1 := make(chan string)
	c2 := make(chan string)

	go func() {
		time.Sleep(1 * time.Second)
		c1 <- "one"
	}()

	go func() {
		time.Sleep(2 * time.Second)
		c2 <- "two"
	}()

	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-c1:
			fmt.Println("received", msg1)
		case msg2 := <-c2:
			fmt.Println("received", msg2)
		}
	}
}

// タイムアウト
func timeoutExample() {
	c1 := make(chan string, 1)
	go func() {
		time.Sleep(2 * time.Second)
		c1 <- "result 1"
	}()

	select {
	case res := <-c1:
		fmt.Println(res)
	case <-time.After(1 * time.Second):
		fmt.Println("timeout 1")
	}
}

// 範囲ループとクローズ
func rangeAndClose() {
	queue := make(chan string, 2)
	queue <- "one"
	queue <- "two"
	close(queue)

	for elem := range queue {
		fmt.Println(elem)
	}
}

func main() {
	fmt.Println("=== 基本的なチャネル ===")
	basicChannel()

	fmt.Println("\n=== バッファ付きチャネル ===")
	bufferedChannel()

	fmt.Println("\n=== チャネルの同期 ===")
	done := make(chan bool, 1)
	go worker(done)
	<-done

	fmt.Println("\n=== チャネルの方向性 ===")
	pings := make(chan string, 1)
	pongs := make(chan string, 1)
	ping(pings, "passed message")
	pong(pings, pongs)
	fmt.Println(<-pongs)

	fmt.Println("\n=== select ===")
	selectExample()

	fmt.Println("\n=== タイムアウト ===")
	timeoutExample()

	fmt.Println("\n=== 範囲ループとクローズ ===")
	rangeAndClose()
}
