package main

import (
	"fmt"
	"io"
	"net"
	"time"
	"zinx/znet"
)

func main() {
	fmt.Println("client start...")

	time.Sleep(1 * time.Second)

	conn, err := net.Dial("tcp", "127.0.0.1:8999")
	if err !=nil {
		fmt.Println("client dial error ", err)
		return
	}

	for {
		// 发送封包的消息
		dp := znet.NewDataPack()
		binaryMsg, err := dp.Pack(znet.NewMsgPackage(1, []byte("zinxV1.0 client test message")))
		if err != nil {
			fmt.Println("pack error:",err)
			return
		}

		if _, err := conn.Write(binaryMsg); err != nil{
			fmt.Println("write error!", err)
			return
		}

		// 先读取 head 部分
		binaryHead := make([]byte, dp.GetHeadLen())
		if _, err := io.ReadFull(conn, binaryHead); err != nil {
			fmt.Println("read head err", err)
			return
		}

		msgHead, err := dp.Unpack(binaryHead)
		if err != nil {
			fmt.Println("client unpack error", err)
			return
		}

		if msgHead.GetMsgLen() > 0 {
			msg := msgHead.(*znet.Message)
			msg.Data = make([]byte, msg.GetMsgLen())

			if _, err := io.ReadFull(conn, msg.Data); err != nil {
				fmt.Println("read msg data error", err)
				return
			}

			fmt.Println("Recv Server msg:id", msg.GetMsgId(),"len=", msg.GetMsgLen(), "data=", string(msg.GetData()))
		}
		// cpu 堵塞
		time.Sleep(1 * time.Second)
	}
}