package main

import (
	"fmt"
	"zinx/ziface"
	"zinx/znet"
)

// ping test 自定义路由
type PingRouter struct {
	znet.BaseRouter
}


func (pr *PingRouter) Handle(request ziface.IRequest){
	fmt.Println("Call Router Handle")
	fmt.Println("recv from client:msgId=", request.GetMsgId(), ",data=", string(request.GetData()))
	err := request.GetConnection().SendMsg(1, []byte("ping...................."))
	 if err != nil {
		fmt.Println(err)
	 }
}


func main(){
	s := znet.NewServer("[zinx V0.5]")
	// s.AddRouter(&PingRouter{})
	s.Serve()
}