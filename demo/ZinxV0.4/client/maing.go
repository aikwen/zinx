package main

import (
	"fmt"
	"net"
	"time"
)

func main() {
	fmt.Println("client start...")

	time.Sleep(1 * time.Second)

	conn, err := net.Dial("tcp", "127.0.0.1:7777")
	if err !=nil {
		fmt.Println("client dial error ", err)
		return
	}

	for {
		_, err :=conn.Write([]byte("hello zinx V0.1.."))
		if err != nil {
			fmt.Println("client write err", err)
			return
		}

		buf := make([]byte, 512)
		cnt, err := conn.Read(buf)
		if err !=nil {
			fmt.Println("client read buf err", err)
			return
		}
		fmt.Printf("server call back:%s, cnt= %d\n",buf, cnt)
		// cpu 堵塞
		time.Sleep(1 * time.Second)
	}
}