package data
import "fmt"
var Countries [2] string

func init (){
	Countries[0] = "argentina"
	Countries[1] = "israe"
	fmt.Println(Countries)
}