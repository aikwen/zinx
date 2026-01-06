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
	fmt.Println("Call ping Router Handle")
	fmt.Println("recv from client:msgId=", request.GetMsgId(), ",data=", string(request.GetData()))
	err := request.GetConnection().SendMsg(200, []byte("ping...................."))
	 if err != nil {
		fmt.Println(err)
	 }
}


// ping test 自定义路由
type HelloRouter struct {
	znet.BaseRouter
}


func (hr *HelloRouter) Handle(request ziface.IRequest){
	fmt.Println("Call hello Router Handle")
	fmt.Println("recv from client:msgId=", request.GetMsgId(), ",data=", string(request.GetData()))
	err := request.GetConnection().SendMsg(201, []byte("hello welcome to zinx"))
	 if err != nil {
		fmt.Println(err)
	 }
}

func main(){
	s := znet.NewServer("[zinx V0.5]")
	s.AddRouter(0, &PingRouter{})
	s.AddRouter(1, &HelloRouter{})
	s.Serve()
}