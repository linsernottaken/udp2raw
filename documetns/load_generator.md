# UDP Load Test Tool

This Go program is a simple **UDP load testing tool** that simulates multiple clients sending packets to a UDP server at a configurable rate.

---

## 🚀 What It Does
- Opens multiple UDP client connections to a target server.  
- Each client sends a specified number of packets at a set rate (`pps`).  
- Continuously reports packets **sent (S)** and **received (R)** per client.  
- Stops gracefully when you press **Ctrl+C**.

---

## ⚙️ How to Run

1. **Build or run directly:**
```bash
   go run main.go -addr 127.0.0.1:12345 -clients 5 -pps 10 -size 256 -packets 100
```

### Flags

| Flag | Description | Default |
|------|--------------|----------|
| `-addr` | UDP server address | `127.0.0.1:12345` |
| `-clients` | Number of concurrent clients | `1` |
| `-pps` | Packets per second per client | `1` |
| `-size` | Packet size in bytes | `128` |
| `-packets` | Number of packets each client sends | `10` |


## Example Output
```bash
🚀 Starting load test:
----------------------------------------------------
   Server Address: 127.0.0.1:12345
   Clients:        5
   Packets/sec:    10
   Packet Size:    256 bytes
   Packets/Client: 100
----------------------------------------------------
C0 - S: 50 - R: 48
C1 - S: 50 - R: 49
...
```

this binary helps you measure performance of server under configurable load.