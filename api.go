package main
import (
	"fmt"
	"time"
	"net/http"
	// "log"
)

func echoTime(http.ResponseWriter, *http.Request) {
	fmt.Println(time.Now())
}


func main(){
	http.HandleFunc("/", echoTime)

	fmt.Println("starting server")

	http.ListenAndServe(":8080", nil)
}
