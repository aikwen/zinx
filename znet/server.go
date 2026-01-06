package znet

import (
	"fmt"
	"net"
	"zinx/utils"
	"zinx/ziface"
)

type Server struct {
	// 服务器名称
	Name string
	// 服务器ip版本
	IPVersion string
	// 服务器监听的ip
	IP string
	// 服务器监听的端口
	Port int

	// 当前 Server 的消息管理模块
	MsgHandler ziface.IMsgHandle

	// 该 server 的连接管理器
	ConnMger ziface.IConnManager

	// 链接开始之前
	OnConnStart func(conn ziface.IConnection)
	OnConnStop func(conn ziface.IConnection)
}


func (s *Server) Start() {
	fmt.Printf("[Zinx] server Name: %s, Listenner at IP: %s, Port:%d is starting\n",
		utils.GlobalObject.Name, utils.GlobalObject.Host, utils.GlobalObject.TcpPort)
	fmt.Printf("[Zinx] Version %s, MaxConn:%d, MaxPackageSize:%d\n",
		utils.GlobalObject.Version,
		utils.GlobalObject.MaxConn,
		utils.GlobalObject.MaxPackageSize,
	)
	fmt.Printf("[Start] Server Listenner at IP: %s, Port %d, is starting\n", s.IP, s.Port)

	go func() {

		s.MsgHandler.StartWorkerPool()
		// 监听服务器地址
		addr, err := net.ResolveTCPAddr(s.IPVersion, fmt.Sprintf("%s:%d", s.IP, s.Port))
		if err != nil {
			fmt.Println("resolve tcp addr error", err)
			return
		}

		listener, err := net.ListenTCP(s.IPVersion, addr)
		if err != nil {
			fmt.Println("listen ", s.IPVersion, ", err,", err)
			return
		}


		fmt.Println("start zinx server success, ", s.Name, " Listening...")
		var cid uint32 = 0

		for {
			conn, err := listener.AcceptTCP()
			if err != nil {
				fmt.Println("Accept err", err)
				continue
			}

			// 设置最大连接个数的判断， 如果超过最大连接数
			if s.ConnMger.Len() >= utils.GlobalObject.MaxConn{
				// TODO 给客户端一个相对应最大连接数错误的包
				fmt.Println("[❌]too Many connection MaxConnection=", utils.GlobalObject.MaxConn)
				conn.Close()
				continue
			}

			// 新的链接进来
			dealConn := NewConnection(s, conn, cid, s.MsgHandler)
			cid++

			// 启动当前的链接业务处理
			go dealConn.Start()
		}
	}()
}

func (s *Server) Stop() {
	// TODO
	fmt.Println("[STOP] zinx server name,", s.Name)
	s.ConnMger.ClearConn()
}

func (s *Server) Serve() {
	// 启动 server 的服务功能
	s.Start()

	// TODO 启动服务器之后的额外业务

	// 堵塞状态
	select{}
}

func (s *Server) AddRouter(msgId uint32, router ziface.IRouter) {
	s.MsgHandler.AddRouter(msgId, router)
	fmt.Println("add Router Success!!!")
}

// NewServer
func NewServer(name string) ziface.IServer {
	s := &Server{
		Name:      utils.GlobalObject.Name,
		IPVersion: "tcp4",
		IP:        utils.GlobalObject.Host,
		Port:      utils.GlobalObject.TcpPort,
		MsgHandler: NewMsgHandle(),
		ConnMger: NewConnManager(),
	}
	return s
}


func (s *Server) GetConnMgr() ziface.IConnManager {
	return s.ConnMger
}


func (s *Server) SetOnConnStart(hookFunc func(ziface.IConnection)){
	s.OnConnStart = hookFunc
}

func (s *Server) SetOnConnStop(hookFunc func(ziface.IConnection)){
	s.OnConnStop = hookFunc
}

func (s *Server) CallOnConnStart(connection ziface.IConnection){
	if s.OnConnStart != nil {
		fmt.Println("---> Call OnConnStart() ....")
		s.OnConnStart(connection)
	}
}

func (s *Server) CallONConnStop(connection ziface.IConnection){
	if s.OnConnStop != nil {
		fmt.Println("---> Call OnConnStart() ....")
		s.OnConnStop(connection)
	}
}