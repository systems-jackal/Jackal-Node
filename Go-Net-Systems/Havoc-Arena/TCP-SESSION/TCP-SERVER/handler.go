package main

import(
    "io"
    "log"
    "net"
    "errors"
)

func handleConn(conn net.Conn){
    defer conn.Close()

    buf:=make([]byte, 1024)

    for{
        n, err := conn.Read(buf)
        if n>0{
            log.Printf("read %d bytes: %q", n, buf[:n])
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