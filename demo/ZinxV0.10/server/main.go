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

	// 注册hook 函数
	s.SetOnConnStart(func(conn ziface.IConnection) {
		fmt.Println("[Hook] DOConnection begin is called..")
		if err := conn.SendMsg(202, []byte("DOConnection begin")); err != nil {
			fmt.Println(err)
		}

		// 给链接设置属性
		fmt.Println("[property]set conn property....")
		conn.SetProperty("Name", "aceId")
		conn.SetProperty("Github", "github.com/aceId")
		conn.SetProperty("Blog", "jianshu/u/12313123")
	})

	s.SetOnConnStop(func(conn ziface.IConnection) {
		fmt.Println("[Hook]DoConnectionLost is called..")
		fmt.Println("conn ID = ", conn.GetConnID(), "is Lost...")

		// 获取链接属性
		if name, err := conn.GetProperty("Name");err==nil{
			fmt.Println("Name=", name)
		}else{
			fmt.Println(err)
		}

		if github, err := conn.GetProperty("Github");err==nil{
			fmt.Println("Github=", github)
		}else{
			fmt.Println(err)
		}

		if blog, err := conn.GetProperty("Blog");err==nil{
			fmt.Println("Blog=", blog)
		}else{
			fmt.Println(err)
		}
	})

	s.AddRouter(0, &PingRouter{})
	s.AddRouter(1, &HelloRouter{})
	s.Serve()
}