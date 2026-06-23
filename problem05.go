package main
import "fmt"

func getGrade(score int) string{
	switch{
	case (score >= 90 && score <=100):
		return fmt.Sprintf("Score %d -> Grade A",score)
	case (score >= 80 && score <90):
		return fmt.Sprintf("Score %d -> Grade B",score)
	case (score >= 70 && score <80):
		return fmt.Sprintf("Score %d -> Grade C",score)
	case (score >= 60 && score <70):
		return fmt.Sprintf("Score %d -> Grade D",score)
	case (score < 60):
		return fmt.Sprintf("Score %d -> Grade E",score)
	default:
		return fmt.Sprintf("Nilai tidak dikenal!")
	}
}

func problem05(){
	var myscore int
	
	fmt.Print("Masukan nilai : ")
	fmt.Scan(&myscore)
	fmt.Println(getGrade(myscore))
}
