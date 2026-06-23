package main
import(
	"fmt"
	"errors"
)

func hitung(a, b float64, op string) (float64, string, error){
	switch{
	case op == "x":
		return a * b, "\t\t|Perkalian  berhasil",nil
	case op == ":":
		if(b==0){
			return 0,"",errors.New("\t\t|tidak boleh bagi dengan nol")
		}
		return a / b, "\t\t|Pembagian berhasil",nil
	case op == "+":
		return a + b, "\t\t|Penjumlahan  berhasil",nil
	case op == "-":
		return a - b, "\t\t|Perkurangan berhasil",nil
	default:
		return 0, "", errors.New("|Operator tidak dikenal")
	}	
}

func tampilkan(a,b float64,op string){
	hasil,pesan,err := hitung(a,b,op)
	if err != nil{
		fmt.Printf("%.0f %s %.0f = error %v\n",a,op,b,err)
	}else{
		fmt.Printf("%.0f %s %.0f = %.0f %s\n",a,op,b,hasil,pesan)
	}	
}

func problem06b() {
	tampilkan(15, 5, "x")
	tampilkan(15, 0, ":")
	tampilkan(15, 5, "-")
}