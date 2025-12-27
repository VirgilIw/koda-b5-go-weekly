package number1

import (
	"errors"
	"fmt"
)

func ProcessNumber(nums []int) (err error) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(r)
			// fmt.Println("jangan panik ya ganteng")
		}
	}()
	if nums == nil {
		return errors.New("No Data Provided")
	}
	if len(nums) == 0 {
		panic("Empty list provided")
	}

	for data := range nums {
		fmt.Println(data * 2)
	}
	return nil
}

// 1. fungsi untuk menangani daftar angka
// jika input bernilai zero value(nil) berikan error "No Data Provided"
// jika daftar inputnya kosong, maka timbulkan panic dengan pesan "empty list provided"
// jika input nya valid, maka tampilkan ke layar hasil perkalian dari masing2 bilangan di dalam input tersebut dengan angka 2
// jangan lupa tangani panicnya
