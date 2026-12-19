package main

import(
	"net"//Go net package for handling network operation(protocols)
	"log"
)
func listenConn()(net.Listener){
	listener, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil{
		log.Println("Server failed to listen", err)
	}
	return listener
}