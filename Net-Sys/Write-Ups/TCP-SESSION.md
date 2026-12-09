## TCP SESSION BREAK DOWN
`TCP` - layer 4 protocol responsible for transprt and flow control for packets in the network.

### Characteristics
- Handling of packet loss and maintaining packet order.
- Flagging of data transmission errors.
- Retransmmision of lost packet(Reorganising disoredered packets).
- Handling Network Congestion.
- Flow Control.

## TCP HANDSHAKE PROCESS
`KEY`: Client(Dialer) & Server(Listener)  

### ->Fisrt Step ###
```
Client will send a packet with the `SYN` flag to the server
The packet informs the server of the client capabilities such as the Hashing and Configuration Suite.
```

### -> Second Step ###
```
The server will respong with its packet with the flag (ACK) & (SYN) set.
The ACK flag confirms that the server recieved the initial SYN packet from the client.
The Server sends with it a SYN flag confirming the window settings and an agreement of the confirmed Suite during the duration of the communication 
```

### -> Third Step ###
```
Client sends back an acknowledge flag (ACK) confirming tat it has recieved the server initial SYN flag
The two nodes may now exchange data.
```

## ->>Note ##
`When you initiate a connection in your code, Go will return either a
connection object or an error. If you receive a connection object, the TCP
handshake succeeded. You do not need to manage the handshake yourself.`