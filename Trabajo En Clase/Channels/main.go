package main

import "fmt"

func CalcularCuadrado (numero int, canal chan int){
	res := num * numcabal <- res
}

func main (){
	canal := make (chan, int)
	go CalcularCuadrado(4,canal)
	resutado := <- canal
	fmt.Println ("El resultado es : ", resultado)
}