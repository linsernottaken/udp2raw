# udp2raw — Quick Start & Test Guide

Minimal, accurate instructions for configuring, building, running the client, and testing with the repository's load generator.

---

## 1) Clone repository

```bash
git clone https://github.com/linsernottaken/udp2raw.git
cd udp2raw
```

---

## 2) Change configuration

Edit the repository's configuration file `config.toml` located at the project root. Example:

```toml
mode = "icmp"
udp_listen_addr = "127.0.0.1:12345"
icmp_listen_ip = "0.0.0.0"
remote_ip = "8.8.8.8"
packet_size = 1024
buffer_size = 1024
log_level = "warn"
log_file = "udp2raw.log"
password = "ircf"
```

Save your changes before building/running.

In **ICMP mode**, the client tests connectivity by sending ICMP echo requests (pings) to `8.8.8.8` and receiving echo replies. This confirms the ICMP path is functional.

---

## 3) Build the client binary

From the repository root run:

```bash
go build -o bin/client cmd/client/main.go
```

This produces `bin/client`.

---

## 4) Run the client

Start the client (requires root):

```bash
sudo ./bin/client
```

The client will read `config.toml` from the repository root by default. If the binary supports flags or a different config path, check `./bin/client -h` for additional options.

---

## 5) Test using the load generator

The repository provides a load generator binary at `bin/load_generator` (or `cmd/load_generator`). Run it like this (from repo root):

```bash
./bin/load_generator
```

You can check the **load_generator documentation** in the `documents` folder for more information on its usage and parameters.
