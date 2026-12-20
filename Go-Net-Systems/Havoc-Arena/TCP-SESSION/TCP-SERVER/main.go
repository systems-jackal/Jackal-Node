package main

func main(){
	listener := listenConn()
	defer listener.Close()
	acceptConn(listener)
}