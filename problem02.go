package main
import(
	"fmt"
	"reflect"
) 


var a int
var b float64

func vartype02(){
	a = 10
	b = 3.5

	// fmt.Println(float64(a)+b)
	fmt.Println(reflect.TypeOf(float64(a)))
	// fmt.Printf("Jumlah : %.2f\n",float64(a)+b)
	tampil := fmt.Sprintf("Jumlah : %.2f\n",float64(a)+b)
	fmt.Println(tampil)

}