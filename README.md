# GoTaskServer – Concurrent Client–Server System in Go

**GoTaskServer** is a concurrent **Client–Server** application built in **Go**, designed to process structured client requests in parallel using **goroutines**.
The system supports multiple simultaneous clients, server-side concurrent data processing, message-level communication, and centralized configuration through a JSON file.

---

## 🔹 Key Features

### **Concurrent Client–Server Architecture**

* Fully implemented using Go's standard networking library (`net`).
* The server listens on a configurable TCP address and accepts multiple clients.
* Each client connection is handled in a **separate goroutine**, ensuring non-blocking, concurrent processing.
* Synchronization is maintained using a **mutex** to safely track active clients.
* Strict control over the maximum number of simultaneous clients based on configuration.

### **Centralized Configuration via JSON**

All runtime parameters are loaded from a single `config.json` file, including:

* **ServerAddress** – the TCP address the server binds to
* **MaxArrayElements** – validation limit for request payload size
* **NumberofClients** – maximum allowed active concurrent clients
* **EnableLogging** – toggles verbose logging for both server and client

Both the server and client load the same configuration structure at startup, ensuring consistent behavior across the system.

### **Structured Communication Protocol**

Communication occurs strictly via TCP message passing.
The protocol enforces clear communication stages:

#### **Connection Phase**

* Client sends its name immediately after connecting.
* Server returns acknowledgment (`OK`) and logs:

  * `Client <Name> connected. Active clients: <n>`


#### **Request Phase**

* Client sends a command consisting of:

```

<task_number> <value1>, <value2>, <value3>, ...

```

* Server logs and processes:

  * `Client <Name> made request with data: <data>`
  * `Server received request.`
  * `Server processing data.`

#### **Response Phase**

* Server returns the computed result string.
* Logs:

  * `Server sends <response> to client <Name>.`
* Client logs:

  * `Client <Name> received response: <response>`

### **Client-Side Execution Modes**

* **Verbose mode** (logging enabled):
  Clients print full connection, request, and response traces.
* **Silent mode** (logging disabled):
  Clients print only the final result received from the server.

### **Scalable and Concurrent Processing**

* Every incoming request is processed independently.
* Server logic supports multiple tasks (problems 1–8), each encapsulated in its own processing function.
* Validation includes:

  * maximum number of allowed data elements
  * rejection of clients when server load exceeds `NumberofClients`
  * graceful closing of the connection and decrementing of active clients

---

## 🔹 System Architecture Overview

### **Server**

* Loads configuration at startup
* Creates TCP listener
* Accepts client connections concurrently
* Manages active client count using mutex synchronization
* Validates and processes requests
* Sends formatted responses
* Logs communication steps when enabled

### **Client**

* Loads configuration
* Connects to server via TCP
* Sends its name for identification
* Reads user input and formats it into protocol-compliant requests
* Prints server responses (verbose or minimal)

### **Concurrency Model**

* **One goroutine per client**
* Safe shared state via `sync.Mutex`
* Allows thousands of clients depending on system limits

---
