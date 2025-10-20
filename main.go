package main

func main() {

}

/* func generator() chan int {

	out := make(chan int)
	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {

		for i := range 10 {

			out <- i + 1
		}
		defer wg.Done()
	}()

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func square(in chan int) chan int {
	out := make(chan int)
	wg := sync.WaitGroup{}

	for v := range in {
		wg.Add(1)
		go func(v int) {
			defer wg.Done()
			out <- v * v
		}(v)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func double(in chan int) chan int {
	out := make(chan int)
	wg := sync.WaitGroup{}

	for v := range in {
		wg.Add(1)
		go func(v int) {
			defer wg.Done()
			out <- v * 2
		}(v)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func pipeLine(in chan int) {
	for v := range in {
		fmt.Println(v)
	}
}

func main() {
	pipeLine(double(square(generator())))
}
*/
/* 1) func main() {
	ch := make(chan struct{})
	wg := sync.WaitGroup{}

	wg.Add(1)
	go func() {
		defer func() {
			close(ch)
			wg.Done()
		}()

		for range 10 {
			fmt.Println("ping")
			ch <- struct{}{}
			<-ch
		}

	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for range ch {
			fmt.Println("pong")
			ch <- struct{}{}
		}
	}()

	wg.Wait()

}   <- ch добавил с подсказкой, просто не знад, что так можно, сам себе усложнил задачу, хотел только один канал юзать 2) func main() {
	wg := sync.WaitGroup{}

	for i := range 5 {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			fmt.Println("worker #", i+1)
		}(i)
	}

	wg.Wait()

}  3) func main() {

	sum := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	count := 0

	wg := sync.WaitGroup{}

	for i := 0; i < len(sum)/2; i++ {
		wg.Add(1)
		go func(ind int) {
			defer wg.Done()
			count += sum[ind]
		}(i)
	}

	for i := len(sum) / 2; i < len(sum); i++ {
		wg.Add(1)
		go func(ind int) {
			defer wg.Done()
			count += sum[ind]
		}(i)
	}

	wg.Wait()
	fmt.Println(count)

} 4) func fetchData(ch chan string) {
	time.Sleep(2 * time.Second)
	ch <- "Movtka"
}

func main() {
	ch := make(chan string)
	for {
		go fetchData(ch)
		select {
		case <-ch:
			fmt.Println("Movtka")
		case <-time.After( time.Second):
			fmt.Println("Timeout")
			close(ch)
			return
		}
	}

} 5) */
