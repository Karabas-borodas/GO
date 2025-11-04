package main

import (
	// "bufio"
	"fmt"
)
func main(){
	// reader:=bufio.NewReader(os.Stdin)
	fmt.Println("Введите первое число:")
	var x float64
	var y float64
	var z string
		_,err:=		fmt.Scanln(&x)
		if err != nil {
        fmt.Println("Ошибка при чтении:", err)
        return
    }
	fmt.Println("Введите знак операции")
	_, err =fmt.Scanln(&z)
		if err != nil {
        fmt.Println("Ошибка при чтении:", err)
        return
    }
	fmt.Println("Введите первое число:")
		_,err=		fmt.Scanln(&y)
		if err != nil {
        fmt.Println("Ошибка при чтении:", err)
        return
    }
		if (z=="/"&&y==0) {
        fmt.Println("Ошибка при чтении:", err)
        return}
switch z{
	case "+":
	fmt.Printf("%0.3f",x+y)
	case "-":
	fmt.Printf("%0.3f",x-y)
	case "*":
	fmt.Printf("%0.3f",x*y)
case "/":
	fmt.Printf("%0.3f",x/y)
default:

	fmt.Printf("Неизвестный оператор")

}
}
