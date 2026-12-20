package main


import(
	"net"
	"log"
)

func acceptConn(listener net.Listener){
	// A for loop is used to enable a server to accept many connections at a go.This is handled in a GO Routine \
	// and a loop back aroung ready to accept the next connection.
	for{
		conn, err := listener.Accept()
		if err != nil{
			log.Println("Accept Connection Error",err)
			continue
		}
		log.Println("Connection Accepted")
        go handleConn(conn)
		
	}
}