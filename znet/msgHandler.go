package znet

import (
	"fmt"
	"zinx/utils"
	"zinx/ziface"
)

type MsgHandle struct {
	// 每个 msgid 对应的处理方法
	Apis map[uint32]ziface.IRouter
	// 复制 worker 取任务的消息队列
	// 业务工作 worker 池的 worker 数量
	TaskQueue []chan ziface.IRequest
	WorkerPoolSize uint32

}

func NewMsgHandle() *MsgHandle {
	return &MsgHandle{
		Apis: make(map[uint32]ziface.IRouter),
		WorkerPoolSize: utils.GlobalObject.WorkerPoolSize,
		TaskQueue: make([]chan ziface.IRequest, utils.GlobalObject.WorkerPoolSize),
	}
}

func (mh *MsgHandle) DoMsgHandler(request ziface.IRequest){
	// 从 request 找到对应的 msgID

	handler, ok := mh.Apis[request.GetMsgId()]
	if !ok {
		fmt.Println("api msgid=", request.GetMsgId(), "is not found")
		return
	}

	handler.PreHandle(request)
	handler.Handle(request)
	handler.PostHandle(request)
}


func (mh *MsgHandle) AddRouter(msgID uint32, router ziface.IRouter){
	if _, ok := mh.Apis[msgID]; ok {
		// id 已经注册
		panic(fmt.Sprint("repeat api, msgID=", msgID))

	}

	mh.Apis[msgID] = router

	fmt.Println("add api msgID=", msgID, "succ")
}


func (mh *MsgHandle)StartWorkerPool() {
	for i :=0; i < int(mh.WorkerPoolSize);i++{
		// 给当前的 worker 对应的 channel 消息队列开辟空间
		mh.TaskQueue[i] = make(chan ziface.IRequest, utils.GlobalObject.MaxWorkerTaskLen)
		// 启动当前的 work， 堵塞等待消息从 channel 传递过来
		go mh.StartOneWorker(i, mh.TaskQueue[i])
	}
}


func(mh *MsgHandle) StartOneWorker(workId int, taskQueue chan ziface.IRequest) {
	fmt.Println("workId=", workId, "is started ....")

	for request := range taskQueue{
		mh.DoMsgHandler(request)
	}
	// for {
	// 	select {
	// 	case request := <- taskQueue:
	// 		mh.DoMsgHandler(request)
	// 	}
	// }
}


func (mh *MsgHandle) SendMsgToTaskQueue(request ziface.IRequest) {
	// 将消息平均分配给不同的 workder
	workerID := request.GetConnection().GetConnID() % mh.WorkerPoolSize
	fmt.Println("Add ConnId=", request.GetConnection().GetConnID(),
			"request MsgID=", request.GetMsgId(),
			"to workerId=", workerID)
	//
	mh.TaskQueue[workerID] <- request
}