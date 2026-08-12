package main
import (
	"net/http"
	"fmt"
	"time"
)

func echoTime() {
	fmt.Println(time.Time())
}

func main(){
	fmt.Printf("hi lol")
	http.ServeContent()
}