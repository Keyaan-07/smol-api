package main
import (
	"fmt"
	"time"
	"net/http"
	"encoding/json"
)

type TimeResponse struct {
	CurrentTime string `json:"current_time"`
}

func echoTime( K http.ResponseWriter, L *http.Request) {
	K.Header().Set("content-type", "application/json")

	var now = time.Now()

	var response = TimeResponse{
		CurrentTime: now.Format("15:04:05"),
	}
	// fmt.Println(time.Now())

	json.NewEncoder(K).Encode(response)
	
}


func main(){
	http.HandleFunc("/time", echoTime)

	fmt.Println("starting server")

	http.ListenAndServe(":8080", nil)
}
