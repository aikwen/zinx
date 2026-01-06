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

func (pr *PingRouter) PreHandle(request ziface.IRequest){
	fmt.Println("Call Router PreHandle")
	_, err := request.GetConnection().GetTCPConnection().Write([]byte("brfore ping...\n"))
	if err !=nil {
		fmt.Println("call back before ping err")
	}
}

func (pr *PingRouter) Handle(request ziface.IRequest){
	fmt.Println("Call Router Handle")
	_, err := request.GetConnection().GetTCPConnection().Write([]byte("ping...\n"))
	if err !=nil {
		fmt.Println("call back ping err")
	}
}

func (pr *PingRouter) PostHandle(request ziface.IRequest){
	fmt.Println("Call Router PostHandle")
	_, err := request.GetConnection().GetTCPConnection().Write([]byte("post ping...\n"))
	if err !=nil {
		fmt.Println("call back post ping err")
	}
}


func main(){
	s := znet.NewServer("[zinx V0.3]")
	// s.AddRouter(&PingRouter{})
	s.Serve()
}