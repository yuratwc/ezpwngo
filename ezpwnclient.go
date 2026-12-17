package ezpwngo

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"os"
)

type PwnClient struct {
	addr   string
	conn   net.Conn
	stdout bool
	reader *bufio.Reader
	writer *bufio.Writer
}

// NewPwnClient creates a new PwnClient instance.
func NewPwnClient(addr string, stdout bool) *PwnClient {
	return &PwnClient{addr: addr, stdout: stdout}
}

// Connect establishes a TCP connection to the specified address.
func (c *PwnClient) Connect() error {
	conn, err := net.Dial("tcp", c.addr)
	if err != nil {
		return err
	}
	c.conn = conn

	c.reader = bufio.NewReader(c.conn)
	c.writer = bufio.NewWriter(c.conn)
	return nil
}

// Close closes the current connection.
func (c *PwnClient) Close() {
	if c.conn != nil {
		c.conn.Close()
	}
}

// RecvBytes receives exactly length bytes from the network.
func (c *PwnClient) RecvBytes(length int) []byte {
	buf := make([]byte, length)
	n, err := c.conn.Read(buf)
	if err != nil {
		return []byte{}
	}
	return buf[:n]
}

// Recv receives up to length characters and returns them as a string.
func (c *PwnClient) Recv(length int) string {
	buf := c.RecvBytes(length)
	if len(buf) > 0 {
		return string(buf)
	}
	return ""
}

// RecvLine reads an entire line of text and returns it including the newline character.
func (c *PwnClient) RecvLine() string {
	buf, err := c.RecvLineBytes()
	if err != nil {
		if buf == nil || len(buf) == 0 {
			return ""
		}
		panic(err)
	}
	if len(buf) <= 0 {
		return string(buf)
	}
	str := string(buf)
	fmt.Println(str)
	return str
}

// RecvLineBytes receives a line as bytes with proper error handling.
func (c *PwnClient) RecvLineBytes() ([]byte, error) {
	line, err := c.reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	// Remove trailing newline if present
	if len(line) > 0 && line[len(line)-1] == '\n' {
		line = line[:len(line)-1]
	}
	return []byte(line), nil
}

// SendLine sends a string line to the remote service and returns the number of bytes sent.
func (c *PwnClient) SendLine(str string) int {
	n, err := c.writer.WriteString(str + "\n")
	if err != nil {
		panic(err)
	}
	c.writer.Flush()
	return n
}

// StartInteractive starts interactive input/output mode with the remote service.
func (c *PwnClient) StartInteractive() {
	scanner := bufio.NewScanner(os.Stdin)
	ctx := context.Background()
	go c.interactiveReceive(ctx)
	for scanner.Scan() {
		c.SendLine(scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Scanner error:", err)
	}
}

// interactiveReceive continuously receives lines from the remote service.
func (c *PwnClient) interactiveReceive(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			line, _ := io.ReadAll(c.conn)
			if len(line) == 0 {
				break
			}
			fmt.Print(string(line))
		}
	}
}
