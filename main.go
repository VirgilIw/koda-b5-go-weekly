package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/virgilIw/koda-b5-go-weekly/internals/number1"
	"github.com/virgilIw/koda-b5-go-weekly/internals/number2"
	"github.com/virgilIw/koda-b5-go-weekly/internals/number3"
	"github.com/virgilIw/koda-b5-go-weekly/internals/number4"
)

func main() {
	// nomor 1
	err := number1.ProcessNumber(nil)
	if err != nil {
		fmt.Println(err)
	}
	number1.ProcessNumber(nil)
	number1.ProcessNumber([]int{})
	number1.ProcessNumber([]int{1, 2, 4})

	// nomor 2
	var fetchWG sync.WaitGroup
	var recvWG sync.WaitGroup

	fetchChan := make(chan string)

	urls := []string{
		"https://fakestoreapi.com/products/1",
		"https://fakestoreapi.com/products/2",
		"https://fakestoreapi.com/products/3",
		"https://fakestoreapi.com/products/4",
		"https://fakestoreapi.com/products/5",
	}

	// receiver
	recvWG.Add(1)
	go func() {
		defer recvWG.Done()
		for data := range fetchChan {
			time.Sleep(time.Second * 2)
			fmt.Printf("\n\nFetched:\n\n %s", data)
		}
	}()

	// fetcher
	fetchWG.Add(len(urls))
	for _, url := range urls {
		go number2.WebFetcher(url, fetchChan, &fetchWG)
	}

	fetchWG.Wait()
	close(fetchChan)

	recvWG.Wait()

	// nomor 3
	um := number3.NewAddUser()

	if err := um.AddUser(1, "Andi"); err != nil {
		fmt.Println("Error:", err)
	}

	if err := um.AddUser(2, "Budi"); err != nil {
		fmt.Println("Error:", err)
	}

	if err := um.AddUser(1, "Duplicate"); err != nil {
		fmt.Println("Error:", err)
	}

	user, err := um.GetUser(1)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("User ditemukan:", user.Id, user.Name)
	}

	// ambil user yang TIDAK ADA
	user, err = um.GetUser(99)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("User ditemukan:", user.Id, user.Name)
	}
	// nomor 4
	var shapes []number4.IGeometry

	shapes = append(shapes,
		number4.Rectangle{Width: 10, Height: 5},
		number4.Circle{Radius: 7},
	)

	for _, shape := range shapes {
		fmt.Printf("Luas: %.2f\n", shape.Area())
	}
}
