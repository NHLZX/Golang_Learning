package main

import (
	"fmt"
	"net"
	"sync"
	"time"
)

type Server struct {
	Ip   string
	Port int
	//在线用户的列表
	Onlinemap map[string]*User
	mapLock   sync.RWMutex
	//消息广播的channel
	Message chan string
}

func NewServer(ip string, port int) *Server {
	server := &Server{
		Ip:        ip,
		Port:      port,
		Onlinemap: make(map[string]*User),
		Message:   make(chan string),
	}
	return server
}

// 广播
func (this *Server) BroadCast(user *User, msg string) {
	sendMsg := "[" + user.Addr + "]" + user.Name + "]" + msg
	this.Message <- sendMsg
}

// 监听Message 一旦有消息就发送给全部的User
func (this *Server) ListenMessage() {
	for {
		msg := <-this.Message
		fmt.Println("我是服务器，我正在发送消息给用户:", msg)
		this.mapLock.Lock()
		for _, cli := range this.Onlinemap {
			cli.C <- msg
		}
		this.mapLock.Unlock()
	}
}

func (this *Server) Handler(conn net.Conn) {
	//TODO handle connection
	fmt.Println("Handling connection from", conn.RemoteAddr())
	//将用户加入表中
	// 1. 创建用户 (传入 this，即当前 server)
	user := NewUser(conn, this)

	// 2. 用户上线 (调用封装好的方法)
	user.Online()
	isLive := make(chan bool)

	//接收客户端的消息
	go func() {
		buf := make([]byte, 4096)
		for {
			//如果连接断开，则下线
			n, err := conn.Read(buf)
			if n == 0 {
				user.Offline()
				return
			}
			if err != nil && err.Error() != "EOF" {
				fmt.Println("Error reading from connection:", err)
				return
			}
			msg := string(buf[:n-1])

			//将得到的消息广播
			user.DoMessage(msg)

			isLive <- true
		}
	}()

	//阻塞
	for {
		select {
		case <-isLive:
			//当前用户是活跃的，应该重置定时器
			//激活select 重置定时器
		case <-time.After(time.Second * 80):
			//已经超时
			//将当前的User强制下线
			user.SendMsg("你被踢下线了")
			//销毁用的资源
			close(user.C)
			conn.Close()
			fmt.Println("Server is running...")
			return
		}
	}
}

func (this *Server) Start() {
	//TODO start server
	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", this.Ip, this.Port))
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
	defer listener.Close()

	//启动监听
	go this.ListenMessage()

	fmt.Println("Server started on", listener.Addr())
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}
		go this.Handler(conn)
	}
}
