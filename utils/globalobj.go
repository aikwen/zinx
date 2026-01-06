package utils

import (
	"encoding/json"
	"os"
	"zinx/ziface"
)

type GlobalObj struct {
	// server
	TcpServer ziface.IServer
	Host string
	TcpPort int
	Name string

	// zinx
	Version string
	MaxConn int           // 允许的最大的链接数
	MaxPackageSize uint32 // 数据包最大值

	//
	WorkerPoolSize uint32
	MaxWorkerTaskLen uint32
}


var GlobalObject *GlobalObj

func (g *GlobalObj) Reload(){
	data, err := os.ReadFile("conf/zinx.json")
	if err != nil {
		panic(err)
	}

	err = json.Unmarshal(data, &GlobalObject)
	if err != nil {
		panic(err)
	}
}



// init 初始化当前的 GlobalObject
func init(){
	GlobalObject = &GlobalObj{
		Name: "ZinvxServerApp",
		Version: "V0.9",
		TcpPort: 8999,
		Host: "0.0.0.0",
		MaxConn: 1000,
		MaxPackageSize: 4096,
		WorkerPoolSize: 10,
		MaxWorkerTaskLen: 1024,
	}

	// 加载参数
	GlobalObject.Reload()
}
