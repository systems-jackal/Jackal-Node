package main

import(
	"net"//Go net package for handling network operation(protocols)
	"log"
	"fmt"
)
func listenConn()(net.Listener){
	fmt.Printf("Server has started Listening\n")
	listener, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil{
		log.Println("Server failed to listen", err)
	}
	fmt.Printf("Bound to %q",listener.Addr())
	return listener
}