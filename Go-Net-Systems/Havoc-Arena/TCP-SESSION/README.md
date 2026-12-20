## TCP Session Breakdown

`TCP` is a Layer 4 (Transport) protocol responsible for reliable, ordered byte-stream delivery, flow control, error checking, and congestion control across a network.

### Characteristics

- **Reliability and ordering:** Detects lost or out-of-order segments, retransmits missing data, and reassembles bytes in order for the application layer.
- **Error detection:** Uses header checksums to flag corrupted segments.
- **Flow control:** Prevents a fast sender from overwhelming a slower receiver's buffer.
- **Congestion control:** Adjusts transmission rates when network links become congested.

---

## TCP Handshake Process

- **Client (Dialer / Active Open):** Initiates the outbound connection.
- **Server (Listener / Passive Open):** Listens on a port and accepts incoming connections.

### Step 1: `SYN`
The client sends a segment with the `SYN` flag set and an Initial Sequence Number (`Seq = X`), along with TCP options such as `Window Size`, `MSS` (Maximum Segment Size), and `SACK`.

### Step 2: `SYN-ACK`
The server responds with `SYN` and `ACK` set, its own Initial Sequence Number (`Seq = Y`), and an acknowledgment of the client's `SYN` (`Ack = X + 1`), along with its own TCP window and option parameters.

### Step 3: `ACK`
The client sends an `ACK` (`Seq = X + 1`, `Ack = Y + 1`) confirming receipt of the server's `SYN`. Both sides are now `ESTABLISHED` and can exchange application data.

| Step | Direction | Flags | Key Fields |
| :--- | :--- | :--- | :--- |
| 1 | Client -> Server | `SYN` | `Seq = X` |
| 2 | Server -> Client | `SYN, ACK` | `Seq = Y`, `Ack = X + 1` |
| 3 | Client -> Server | `ACK` | `Seq = X + 1`, `Ack = Y + 1` |

> **Note (Go):** When you dial or accept a connection in Go (`net.Dial` / `listener.Accept`), the OS kernel completes the TCP handshake and returns a `net.Conn` (or an error). You do not manage TCP handshake packets directly in application code.

---

## Sequence and Acknowledgment Numbers

- **Sequence Number (`Seq`):** Tracks the byte offset of the first data byte in the current segment (or `1` logical sequence unit for `SYN` and `FIN` flags).
- **Acknowledgment Number (`Ack`):** Indicates the **next** sequence number the sender expects to receive from the peer, confirming all prior bytes arrived.

1. **Client sends data:** Client transmits a segment with `Seq = X` carrying `N` bytes of payload.
2. **Server acknowledges:** Server replies with `Ack = X + N` to confirm receipt of those `N` bytes and tell the client which byte to send next, while using the server's own `Seq` for outbound data.

---

## Receive Buffer and Window Size

- **Receive Buffer:** Memory allocated by the OS kernel to hold incoming TCP data until the application reads it.
- **Window Size (`rwnd`):** The number of bytes of free receive buffer space the receiver can accept right now, advertised in TCP headers.
- **Sliding Window:** The sender tracks how many unacknowledged bytes it can have in flight based on the receiver's advertised window and available congestion window, advancing the window as `ACK`s arrive and the application drains the buffer.

---

## Gracefully Terminating TCP Sessions

Either endpoint can initiate a graceful close by sending a `FIN` segment once it has no more data to send. (Below shows the **client** initiating the close; swap client/server states if the server initiates first.)

1. **Client sends `FIN`:** Client transitions from `ESTABLISHED` to `FIN_WAIT_1` while waiting for the server's `ACK`.
2. **Server `ACK`s `FIN`:** Server receives the `FIN`, transitions from `ESTABLISHED` to `CLOSE_WAIT` (notifying the application of EOF), and sends an `ACK`. Client moves from `FIN_WAIT_1` to `FIN_WAIT_2`.
3. **Server sends `FIN`:** Once the server finishes sending any remaining data and closes its side, it sends a `FIN` and transitions from `CLOSE_WAIT` to `LAST_ACK`.
4. **Client sends final `ACK` and enters `TIME_WAIT`:** Client receives the server's `FIN`, sends a final `ACK`, and enters `TIME_WAIT` for `2 * MSL` (twice the **Maximum Segment Lifetime**, typically 30 seconds to 2 minutes depending on OS configuration).
5. **Server closes:** Upon receiving the client's final `ACK`, the server transitions from `LAST_ACK` to `CLOSED`. After `2 * MSL` elapses, the client transitions from `TIME_WAIT` to `CLOSED`.

- **Maximum Segment Lifetime (`MSL`):** The maximum time a TCP segment can remain in transit across the network before being discarded. `TIME_WAIT` (`2 * MSL`) ensures a lost final `ACK` can be retransmitted and prevents delayed segments from a closed connection from corrupting a new connection on the same socket tuple.

---

## Handling Less Graceful Termination

When a graceful `FIN` exchange cannot happen, TCP uses `RST` (Reset) segments to tear down the connection immediately.

- **Abrupt process crash:** If an application crashes or exits unexpectedly (for example, via `SIGKILL`), the OS kernel reclaims its sockets and drops socket state without completing a `FIN` handshake.
- **Kernel `RST` response:** If the remote peer sends a segment to a closed or non-existent socket, the receiving kernel responds with a `RST` packet to signal that the endpoint cannot accept traffic on that connection.
- **Sender behavior and unacknowledged data:** When the sender receives `RST`, its kernel immediately tears down the local socket and returns a reset error (such as `ECONNRESET` / "connection reset by peer"). Any unacknowledged data in flight may have been discarded before the application processed it.
- **Middlebox and firewall `RST`s:** Firewalls, middleboxes, or security appliances can send `RST` packets to one or both sides to drop a session mid-stream—for instance, due to idle state timeouts, policy blocks, or connection tracking limits.

**Practical Session of establishing connection by using Go's Standard Library.**
---
[`Practical Documentation TCP-SESSION`](https://github.com/systems-jackal/Jackal-Node/blob/main/Go-Net-Systems/Havoc-Arena/TCP-SESSION/README.md)
---
[`TCP-SERVER`](https://github.com/systems-jackal/Jackal-Node/tree/main/Go-Net-Systems/Havoc-Arena/TCP-SESSION/TCP-SERVER)
---
[`TCP-CLIENT`](https://github.com/systems-jackal/Jackal-Node/tree/main/Go-Net-Systems/Havoc-Arena/TCP-SESSION/TCP-CLIENT)
---
## TCP CLIENT ESTABLISHING A CONNECTION WITH THE SERVER
Here we have a client dialing to the server, initaiting a connection with the listening port of the server.

