package main

import(
	"log"
)

func main(){
	conn:=dialServer()
	defer conn.Close()
	log.Println("Connected to", conn.RemoteAddr())
}