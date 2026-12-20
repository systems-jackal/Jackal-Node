//The process of initiating a TCP connection with a
//server listening to 127.0.0.1 on a random port.
package main
import(
	"net"
	"log"
)

func dialServer() net.Conn{
	conn, err := net.Dial("tcp", "127.0.0.1:8080")
	if err != nil{
		log.Fatalln(err)
	}
	return conn
}

