package main
import "fmt"

func maximo(nums []int, canal chan int) {
	mayor := nums[0]
	for _, n := range nums {
		if n > mayor {
			mayor = n
		}
	}
	canal <- mayor
}

func producto(nums []int, canal chan int) {
	prod := 1
	for _, n := range nums {
		prod *= n
	}
	canal <- prod
}

func pares(nums []int, canal chan int) {
	total := 0
	for _, n := range nums {
		if n%2 == 0 {
			total++
		}
	}
	canal <- total
}

func main() {
	var n int
	fmt.Print("¿Cuántos números?: ")
	fmt.Scan(&n)

	nums := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Print("Número: ")
		fmt.Scan(&nums[i])
	}

	chMax := make(chan int)
	chProd := make(chan int)
	chPar := make(chan int)

	go maximo(nums, chMax)
	go producto(nums, chProd)
	go pares(nums, chPar)

	fmt.Println("Máximo:", <-chMax)
	fmt.Println("Producto:", <-chProd)
	fmt.Println("Pares:", <-chPar)
}