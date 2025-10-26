package main

import "fmt"

func main() {
	datas := []int{1, 4, 2, 5, 3}

	fmt.Println("Data Sekarang")
	fmt.Println(datas)

	for i := 0; i < len(datas)-1; i++ {

		swap := false
		for j := 0; j < len(datas)-1-i; j++ {

			if datas[j] > datas[j+1] {
				temp := datas[j]
				datas[j] = datas[j+1]
				datas[j+1] = temp

				swap = true
			}
		}

		if !swap {
			break
		}
	}

	fmt.Println("Data Urut")
	fmt.Println(datas)
}
