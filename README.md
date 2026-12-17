# EZPWNGO

EZPWNGO is a Go library designed to simplify pointer manipulation during penetration testing operations and provide network communication utilities for interacting with penetration testing services.

## Installation

```bash
go get github.com/yuratwc/ezpwngo
```

Add to your go.mod:

```
github.com/yuratwc/ezpwngo v0.1.0
```

## Usage Examples

### Working with Pointers (Ptr64)

EZPWNGO provides a `Ptr64` structure that wraps a 64-bit pointer value with conversion operations. The bytes are stored in **little-endian** format.

```go
package main

import (
    "fmt"
    "github.com/yuratwc/ezpwngo"
)

func main() {
    // Create pointer from hex string
    ptr := ezpwngo.NewPtr64FromString("0xdeadbeef00001234")
    
    // Convert to bytes (little-endian format)
    bytes := ptr.ToBytes()
    
    // Convert back to hex string
    hexStr := ptr.ToString()
    
    fmt.Printf("Pointer: %s\n", hexStr)
}
```

**Bug Fixed:** The original implementation incorrectly converted bytes in big-endian order. This has been corrected to use proper little-endian format where the least significant byte comes first.

### Using PwnClient

The `PwnClient` type facilitates communication with penetration testing frameworks via TCP connections.

```go
package main

import (
    "log"
    "github.com/yuratwc/ezpwngo"
)

func main() {
    // Create client connecting to local penetration testing service
    client := ezpwngo.NewPwnClient("localhost:25555", true)
    
    // Connect with proper error handling
    if err := client.Connect(); err != nil {
        log.Fatal(err)
    }
    defer client.Close()
    
    // Receive initial prompt from service (returns line + newline)
    line, _ := client.RecvLineBytes()
    fmt.Printf("Received: %s\n", string(line))
    
    // Send shell payload (e.g., print PID/PPID of current process)
    client.SendLine("%40$p")  // printf "$@" output
    
    // Start interactive mode
    client.StartInteractive()
}
```

## Components

### Ptr64 Structure

A type for 64-bit pointer manipulation:

| Method | Description |
|--------|-------------|
| `NewPtr64FromString(s string)` | Parses a hexadecimal string to create a `Ptr64` value |
| `ToBytes() []byte` | Converts the pointer to an 8-byte byte slice in little-endian format |
| `ToString() string` | Formats the pointer as a lowercase hexadecimal string |

### PwnClient Type

Handles TCP communication with penetration testing services:

| Method | Description |
|--------|-------------|
| `NewPwnClient(addr, stdout) *PwnClient` | Creates a new client instance |
| `Connect() error` | Establishes a TCP connection; returns error on failure |
| `Close()` | Closes the active connection safely |
| `RecvBytes(length int) []byte` | Receives exactly `length` bytes from the network |
| `Recv(length int) string` | Receives up to `length` characters and returns as string |
| `RecvLine() string` | Reads an entire line of input including the newline character |
| `RecvLineBytes() ([]byte, error)` | Receives a line as bytes with proper error handling |
| `SendLine(str string) int` | Sends a string line (including newline) to remote service; returns bytes sent |
| `StartInteractive()` | Begins interactive input/output mode with the remote service |

## Bug Fixes Applied

### 1. ezptr.go - Big Endian to Little Endian

**Original Issue:** The `ToBytes()` method incorrectly ordered bytes in big-endian format (most significant byte first), contradicting its comment and the standard x86 architecture convention.

**Fix Applied:** Changed to proper little-endian format where the least significant byte comes first:
```go
func (p Ptr64) ToBytes() []byte {
    r := make([]byte, 8)
    for i := 0; i < 8; i++ {
        r[i] = byte(p >> (uint(8 - i) * 8) & 0xFF)
    }
    return r
}
```

### 2. ezpwnclient.go - Infinite Loop in interactiveReceive()

**Original Issue:** The `interactiveReceive()` method used `for true {` which creates an infinite loop with no exit condition.

**Fix Applied:** Changed to use a context-based termination pattern:
```go
func (c *PwnClient) interactiveReceive(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            return
        default:
            // Read from connection...
        }
    }
}
```

### 3. ezpwnclient.go - Error Handling in RecvLine() and SendLine()

**Original Issue:** 
- `RecvLine()` used `panic(err)` instead of proper error handling
- `SendLine()` always panicked on write error

**Fix Applied:** 
- Changed `RecvLineBytes()` to return error properly: `(line, err := c.reader.ReadString('\n'))`
- `RecvLine()` now returns empty string or panics only for unexpected errors
- Added proper nil checks before calling Close()

## Example Penetration Testing Scenario

EZPWNGO can be used with penetration testing frameworks that communicate via TCP. A common use case is sending shell payloads:

```go
// Connect to the framework service
client := ezpwngo.NewPwnClient("10.0.0.55:25555", false) // stdout=false to capture output
if err := client.Connect(); err != nil {
    log.Fatal(err)
}
defer client.Close()

// Send a payload that outputs PID and PPID (process identification)
client.SendLine("%40$p")  // printf "$@" - prints pid/ppid of injected process

// Interactive mode for debugging
client.StartInteractive()
```

## Security Disclaimer

**EZPWNGO is designed for authorized penetration testing and security research only.**

Using this library to interact with systems you do not own or have explicit written authorization to test may violate:
- Computer Fraud and Abuse Act (CFAA) in the United States
- Computer Misuse Act in the United Kingdom
- Various computer crime laws globally

**Always obtain proper written consent before using tools like EZPWNGO on any system.** Unauthorized use is prohibited.

## License

Copyright © 2024 EZPWNGO Project. All Rights Reserved.
