package ziface


type IMsgHandle interface{
	// 执行对应的 Router 消息处理方法
	DoMsgHandler(request IRequest)
	// 为消息添加具体的处理逻辑

	AddRouter(uint32, IRouter)

	StartWorkerPool()

	SendMsgToTaskQueue(IRequest)
}