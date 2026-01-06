package znet

import (
	"errors"
	"fmt"
	"sync"
	"zinx/ziface"
)

type ConnManager struct {
	connections map[uint32]ziface.IConnection
	connLock sync.RWMutex
}

func NewConnManager() *ConnManager {
	return &ConnManager{
		connections: make(map[uint32]ziface.IConnection),
	}
}

func (cm *ConnManager) Add(conn ziface.IConnection){
	cm.connLock.Lock()
	defer cm.connLock.Unlock()
	cm.connections[conn.GetConnID()] = conn
	fmt.Println("connectionid=",conn.GetConnID(), " add to ConnManager succ, conn num=", cm.Len())

}

func (cm *ConnManager) Remove(conn ziface.IConnection){
	cm.connLock.Lock()
	defer cm.connLock.Unlock()
	delete(cm.connections, conn.GetConnID())
}

// 根据 connID 获取连接
func (cm *ConnManager) Get(ConnID uint32) (ziface.IConnection, error){
	cm.connLock.RLock()
	defer cm.connLock.RUnlock()
	if conn, ok := cm.connections[ConnID]; ok {
		return conn, nil
	}else{
		return nil, errors.New("connection not found!")
	}
}

// 得到当前连接总数
func (cm *ConnManager) Len() int{
	return len(cm.connections)
}

// 清除并终止所有的连接
func (cm *ConnManager) ClearConn(){
	cm.connLock.Lock()
	defer cm.connLock.Unlock()
	for connID, conn := range cm.connections {
		conn.Stop()
		delete(cm.connections, connID)
	}
	fmt.Println("Clear all connections succ!")
}
