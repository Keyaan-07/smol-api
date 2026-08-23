package main
import (
	"fmt"
	"time"
	"net/http"
	"encoding/json"
	"strings"
)

type TimeResponse struct {
	CurrentTime string `json:"current_time"`
	TimeZone string `json:"Timezone"`
	GMTOffset string `json:"GMTOffset`
}

func echoTime( K http.ResponseWriter, L *http.Request) {
	K.Header().Set("content-type", "application/json")

	var now = time.Now()

	var response = TimeResponse{
		CurrentTime: now.Format("15:04:05"),
		TimeZone: now.Format("MST"),
		GMTOffset: now.Format("-07:00"),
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

type shoutWord struct {
	DontShoutEnteredWord string `json:"You said"`
	ShoutEnteredWord string `json:"API SAYS"`
}

func shout(K http.ResponseWriter, L *http.Request) {
	K.Header().Set("content-type", "application/json")

	var entered_word = L.URL.Query().Get("word")

	var big_word = (strings.ToUpper(entered_word)+"!!!")

	var response = shoutWord{
		DontShoutEnteredWord: entered_word,
		ShoutEnteredWord: big_word,
	}

	json.NewEncoder(K).Encode(response)
}

func main(){
	http.HandleFunc("/time", echoTime)
	http.HandleFunc("/", echoPath)
	http.HandleFunc("/shout", shout)

	fmt.Println("starting server")

	http.ListenAndServe(":80", nil) // changed to port 80 cuz i'm hosting on nest
}
