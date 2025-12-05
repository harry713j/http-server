# HTTP Server 

A lightweight HTTP server implementation written in Go.
It includes a fully custom HTTP request parser and a minimal response writer, letting you understand and control the full request/response lifecycle without relying on Go’s net/http high-level APIs.

## ✨ Features

### 🚀 Custom HTTP Request Parsing
Parses raw incoming TCP data into structured HTTP requests:

Request line (method, path, version)

Headers

Body (supports Content-Length)

### 📡 Response Writer
Sends valid HTTP responses including:

Status line

Headers

Body

### 🔗 Connection Handling

Each client connection handled in a goroutine

Graceful shutdown support (if implemented)

Logs incoming connections and parsed requests


### 🧠 How It Works
1. Accepting a Connection

The server listens on a TCP socket and spawns a goroutine per incoming connection.

2. Parsing Incoming Data

Your custom parser reads the raw bytes and extracts:

Method

Path

HTTP version

Headers

Body (if any)

Example parsed request:

GET /hello HTTP/1.1
Host: localhost:8080
User-Agent: curl/7.88.1
Accept: */*

3. Building the Response

A simple response builder writes:

HTTP/1.1 200 OK
Content-Length: <len>
Content-Type: text/plain

Hello World!

4. Closing Connection

After responding, the connection is closed unless Connection: keep-alive is implemented.
