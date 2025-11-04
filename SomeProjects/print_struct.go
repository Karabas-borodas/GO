package main

import "fmt"
type str struct {
    name string
    age  int
}
func main() {
var tom str=str{"Tom", 12}
var ed str=str{"Ed", 14}

fmt.Printf("%v",tom)
fmt.Printf("%v\n",ed)
fmt.Printf("%s %d",tom.name, tom.age)

}
