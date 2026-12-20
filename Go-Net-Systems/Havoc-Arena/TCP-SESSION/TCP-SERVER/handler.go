package main

import(
    "io"
    "log"
    "net"
    "errors"
)

func handleConn(conn net.Conn){
    defer conn.Close()
    log.Println("client connected:", conn.RemoteAddr())
    buf:=make([]byte, 1024)

    for{
        n, err := conn.Read(buf)
        if n>0{
            //Print the log message showing how much data has been recieved.
            log.Printf("read %d bytes: %q", n, buf[:n])
            //Echo:Send the same bytes back to the client
            _, werr := conn.Write(buf[:n])
            if werr != nil{
            log.Println("write error:", werr)
	        return
            }
        }

        if err!=nil{
            // errors.Is unwraps errors if needed and detects a clean client close.
             if errors.Is(err, io.EOF) {
                log.Println("client closed connection")
                     return
                }
                // Any other error (reset, broken pipe, timeout, etc.) ends this handler.
                log.Println("read error:", err)
                return
        }
    }
}