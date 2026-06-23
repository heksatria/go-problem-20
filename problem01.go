package main
import "fmt"

var name string = ""
var age int = 0
var gpa float64 = 0.00
var isActive bool = false

func vartype01(){
	name = "Alpadangy"
	age = 28
	gpa = 3.85
	isActive = true

	// fmt.Println("Nama : ",name)
	// fmt.Println("Umur : ",age)
	// fmt.Println("GPA : ",gpa)
	// fmt.Println("Aktif : ",isActive)

	fmt.Printf("Nama : %s \nUmur : %d \nGPA : %.2f \nAktif : %t\n",name,age,gpa,isActive)

}