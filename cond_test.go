package golanggoroutines

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

var locker = sync.Mutex{}
var condition = sync.NewCond(&locker)
var group = sync.WaitGroup{}

func WaitCondition(value int) {
	defer group.Done()
	group.Add(1)

	condition.L.Lock()
	condition.Wait()

	fmt.Println("Done", value)

	condition.L.Unlock()
}

func TestCond(t *testing.T) {
	for i := 0; i < 10; i++ {
		go WaitCondition(i)
	}

	// Signal() hanya akan membolehkan 1 proses per iterasi
	go func() {
		for i := 0; i < 10; i++ {
			time.Sleep(1 * time.Second)
			condition.Signal()
		}
	}()

	// Broadcast akan memperbolehkan go routine menjalankan fungsinya.
	// go func() {
	// 	time.Sleep(1 * time.Second)
	// 	condition.Broadcast()
	// }()

	group.Wait()
}
