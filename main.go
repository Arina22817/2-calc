package main
import "fmt"

func main() {
	var op string
fmt.Print("Введите нужную операцию (SUM, AVG, MED): ")
fmt.Scan(&op)
fmt.Print("Введите числа через запятую: ")
var a []int
for {
	var x int
	if _, err := fmt.Scanf("%d,", &x); err == nil {
		a =append(a, x)
	} else {
		fmt.Scanf("%d", &x)
		a = append(a, x)
		break
	}
}
result := calculate(op, a)
fmt.Println(result)

}

func calculate(op string, a []int) float64 {
	if len(a) == 0 {
		return 0
	}
	switch op {
	case "SUM":
		s := 0
		for _, v := range a {
			s += v 
		}
		return float64(s)
	case "AVG":
		s := 0
		for _, v := range a {
			s += v 
		}
		return float64(s) / float64(len(a))
	case "MED":
		b := make([]int, len(a))
		for i := 0; i < len(a); i++ {
			b[i] = a[i]
		}
		for i := 0; i < len(b); i++ {
			for j := 0; j < len(b)-1; j++{
				if b[j] > b[j+1] {
					b[j], b[j+1] = b[j+1], b[j]
				}
			}
		}
		n := len(b)
		if n%2 == 1 {
			return float64(b[n/2])
		} else {
			return float64(b[n/2-1]+b[n/2])/ 2
		}
	default:
		fmt.Println("Неверная операция")
		return 0
	}

}