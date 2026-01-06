package znet

import "zinx/ziface"

type BaseRouter struct{}

// 处理conn 业务之前的方法
func (br *BaseRouter) PreHandle(request ziface.IRequest){}
// 处理conn 业务的主方法
func (br *BaseRouter)  Handle(request ziface.IRequest){}
// 处理conn 业务之后的方法
func (br *BaseRouter)  PostHandle(request ziface.IRequest){}