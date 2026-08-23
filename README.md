# smol-api

A small, lightweight API written in go lang just for the purposes of learning a new language and doing software after a long time!!

Note: This API is a small silly project and has no real-world usage. 

Click [here](http://keyaan.hackclub.app) for the demo

## Features
`/time`: returns the current server time, along with GMT offset and the server time zone.  
`/shout?word=hi`: capitalises the input word and adds exclamation marks at the end of the string  
`/`(everything else): intercepts the request and throws back the same path as a JSON response!

## How to run ts:
1. clone this repository by running `git clone https://github.com/Keyaan-07/smol-api`. 
2. Go into the `/smol-api` folder and run `go run api.go`
3. Open your favourite browser and go to localhost:80/time to get the current time from `/time` endpoint.
4. You're done!
