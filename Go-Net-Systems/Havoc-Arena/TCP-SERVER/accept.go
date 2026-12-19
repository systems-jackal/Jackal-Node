package main


import(
	"net"
	"log"
)

func acceptConn(listener net.Listener){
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