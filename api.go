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

type pathResponse struct {
	EchoPathResponse string `json:"current_path"`
}

func echoPath( K http.ResponseWriter, L *http.Request) {
	K.Header().Set("content-type", "application/json")
	var currentPath = L.URL.Path
	
	var cleanPath = currentPath[1:]
	
	fmt.Println(cleanPath)

	var response = pathResponse{
		EchoPathResponse: cleanPath,
	}

	json.NewEncoder(K).Encode(response)

}


func main(){
	http.HandleFunc("/time", echoTime)
	http.HandleFunc("/", echoPath)

	fmt.Println("starting server")

	http.ListenAndServe(":8080", nil)
}
