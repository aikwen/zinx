package znet

import (
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"zinx/utils"
	"zinx/ziface"
)

type Connection struct {
	// 当前Conn 属于哪个 Server 的
	TcpServer ziface.IServer
	// 当前链接的 socket tcp
	Conn *net.TCPConn

	// 链接的ID
	ConnID uint32

	// 当前链接状态
	isClosed bool

	// 告知当前链接已经退出/停止
	ExitChan chan bool

	// 无缓冲管道，用于读、写 goroutine 之间的消息通信
	msgChan chan []byte

	// 该链接处理的方法 Router
	MsgHandler ziface.IMsgHandle

	// 链接属性集合
	property map[string]any
	// 保护链接属性的锁
	propertyLock sync.RWMutex
}


func NewConnection(tcpServer ziface.IServer, conn *net.TCPConn, connID uint32, msgHandler ziface.IMsgHandle) *Connection {
	c := &Connection{
		TcpServer: tcpServer,
		Conn: conn,
		ConnID: connID,
		MsgHandler: msgHandler,
		isClosed: false,
		ExitChan: make(chan bool, 1),
		msgChan: make(chan []byte),
		property: make(map[string]any),
	}

	// conn 加入到 connManager 中
	c.TcpServer.GetConnMgr().Add(c)
	return c
}

func (c *Connection) StartReader(){
	fmt.Println("Reader Groutine is running...")
	defer fmt.Println("[Reader is exit], connID=", c.ConnID, "remote addr is ", c.RemoteAddr().String())
	defer c.Stop()


	for {

		//
		dp := NewDataPack()

		headData := make([]byte, dp.GetHeadLen())
		_, err := io.ReadFull(c.GetTCPConnection(), headData)
		if err != nil {
			fmt.Println("read msg head error", err)
			break
		}

		msg, err := dp.Unpack(headData)
		if err != nil {
			fmt.Println("unpack error", err)
			break
		}

		var data []byte
		if msg.GetMsgLen() > 0{
			data = make([]byte, msg.GetMsgLen())
			_, err := io.ReadFull(c.GetTCPConnection(), data)
			if err != nil {
				fmt.Println("read msg data error", err)
				break
			}
		}

		msg.SetData(data)

		// 得到当前conn数据的Request请求数据
		req := Request{
			conn: c,
			msg: msg,
		}

		if utils.GlobalObject.WorkerPoolSize > 0{
			// 调用路由
			c.MsgHandler.SendMsgToTaskQueue(&req)
		}else{
			go c.MsgHandler.DoMsgHandler(&req)
		}

	}

}

// 专门发送给客户端消息的模块
func (c *Connection) StartWriter(){
	fmt.Println("[writer goroutine is running]")
	defer fmt.Println(c.RemoteAddr().String(), "[conn writer exit!]")

	for {
		select {
		case data := <- c.msgChan:
			// 有数据
			if _, err := c.Conn.Write(data); err != nil {
				fmt.Println("send data error", err)
				return
			}
		case <- c.ExitChan:
			return
		}
	}
}

// Start 启动链接 让当前的链接准备开始工作
func (c *Connection) Start(){
	fmt.Println("Conn Start().. ConnID=", c.ConnID)

	// 启动当前链接的读数据的业务
	go c.StartReader()
	// 启动当前链接写数据的业务
	go c.StartWriter()

	// 调用 hook 方法
	c.TcpServer.CallOnConnStart(c)

}

// 停止链接 结束当前链接的工作
func (c *Connection) Stop(){
	fmt.Println("Conn Stop() ... ConnID=", c.ConnID)

	if c.isClosed {
		return
	}

	c.isClosed = true

	// hook
	c.TcpServer.CallONConnStop(c)

	// 关闭 socket 连接
	c.Conn.Close()

	c.ExitChan <- true

	// 将当前连接从 ConnMgr 中摘除掉
	c.TcpServer.GetConnMgr().Remove(c)

	// 关闭管道
	close(c.ExitChan)
	close(c.msgChan)
}

// 获取当前链接的绑定 socket conn
func (c *Connection) GetTCPConnection() *net.TCPConn{
	return c.Conn
}

// 获取当前链接模块的链接 ID
func (c *Connection) GetConnID() uint32 {
	return c.ConnID
}

// 获取远程客户端的 TCP 状态、IP、Port
func (c *Connection) RemoteAddr() net.Addr{
	return c.Conn.RemoteAddr()
}

// 发送数据，将数据发送给远程的客户端
func (c *Connection) SendMsg(msgId uint32, data []byte) error {
	if c.isClosed {
		return errors.New("Connection closed when send msg")
	}

	dp := NewDataPack()

	binaryMsg, err := dp.Pack(NewMsgPackage(msgId, data))
	if err != nil {
		fmt.Println("pack error msg id=", msgId)
		return errors.New("pack error msg")
	}

	// 发送到管道中
	c.msgChan <- binaryMsg

	return nil
}



func (c *Connection) SetProperty(key string, value any){
	c.propertyLock.Lock()
	defer c.propertyLock.Unlock()

	c.property[key] = value
}

func (c *Connection) GetProperty(key string) (any, error){
	c.propertyLock.RLock()
	defer c.propertyLock.RUnlock()
	if value, ok := c.property[key]; ok {
		return value, nil
	}else{
		return nil, errors.New("no property")
	}
}

func (c *Connection) RemoveProperty(key string){
	c.propertyLock.Lock()
	defer c.propertyLock.Unlock()

	delete(c.property, key)
}