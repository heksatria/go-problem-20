package main
import "fmt"

const (
	GUEST = iota
	USER
	ADMIN
	SUPERADMIN
)

func constiota(){
	// const GUEST = 0
	// const USER = 1
	// const ADMIN = 2
	// const SUPERADMIN = 3

	level := fmt.Sprintf("Kode Guest : %d\nUser : %d\nAdmin : %d\nSuperadmin : %d\n",GUEST,USER,ADMIN,SUPERADMIN)
	fmt.Println(level)

}