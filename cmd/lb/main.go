package main

import (
	"io"
	"log"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	log.Println("Load Balancer listening on :8080")
	log.Println("Forwarding to localhost:8081")

	for {
		clientConn, err := listener.Accept()
		if err != nil {
			log.Println("Failed to accept connection:", err)
			continue
		}

		go handleConnection(clientConn)
	}
}

func handleConnection(clientConn net.Conn) {
	defer clientConn.Close()

	backendConn, err := net.Dial("tcp", "localhost:8081")
	if err != nil {
		log.Println("Failed to connect to backend:", err)
		return
	}
	defer backendConn.Close()

	log.Printf("New connection from %s to backend", clientConn.RemoteAddr())

	// 双方向のデータ転送を開始
	// エラーチャンネルを作成
	errc := make(chan error, 2)

	go func() {
		_, err := io.Copy(backendConn, clientConn)
		errc <- err
	}()

	go func() {
		_, err := io.Copy(clientConn, backendConn)
		errc <- err
	}()

	err = <-errc
	if err != nil && err != io.EOF {
		log.Println("Connection error:", err)
	}
}
