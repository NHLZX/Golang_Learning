package main

import (
	"net"
	"strings"
)

type User struct {
	Name   string
	Addr   string
	C      chan string
	conn   net.Conn
	server *Server
}

func NewUser(conn net.Conn, server *Server) *User {
	userAddr := conn.RemoteAddr().String()
	user := &User{
		Name:   userAddr,
		Addr:   userAddr,
		C:      make(chan string),
		conn:   conn,
		server: server, // 保存 server
	}
	go user.ListenMessage()
	return user
}

func (this *User) Online() {
	// 用户上线，将用户加入到 onlineMap 中
	this.server.mapLock.Lock()
	this.server.Onlinemap[this.Name] = this
	this.server.mapLock.Unlock()

	// 广播当前用户上线消息
	this.server.BroadCast(this, "已上线")
}

func (this *User) Offline() {
	// 用户下线，将用户从 onlineMap 中删除
	this.server.mapLock.Lock()
	delete(this.server.Onlinemap, this.Name)
	this.server.mapLock.Unlock()

	// 广播当前用户下线消息
	this.server.BroadCast(this, "已下线")
}

func (this *User) DoMessage(msg string) {
	//this.server.BroadCast(this, msg)
	if msg == "who" {
		//查询当前有哪些用户
		this.server.mapLock.Lock()
		for _, user := range this.server.Onlinemap {
			onlineMsg := "[" + user.Addr + "]" + user.Name + ":" + "在线...\n"

			//谁发的消息 就发给谁查询信息，这并不是广播的
			this.SendMsg(onlineMsg)
		}
		this.server.mapLock.Unlock()
	} else if len(msg) > 7 && msg[:7] == "rename|" {
		//消息格式 rename|张三
		newName := strings.Split(msg, "|")[1]
		// 判断 name 是否存在
		_, ok := this.server.Onlinemap[newName]
		if ok {
			this.SendMsg("当前用户名已被使用\n")
		} else {
			this.server.mapLock.Lock()
			// 删除原来的用户名
			delete(this.server.Onlinemap, this.Name)
			// 更新用户的 name
			this.Name = newName
			// 以新用户名加入 map
			this.server.Onlinemap[this.Name] = this
			this.server.mapLock.Unlock()
			this.SendMsg("您已更新用户名为:" + this.Name + "\n")
		}
	} else if len(msg) > 4 && msg[:3] == "to|" {
		//私聊消息格式 to|张三|消息内容
		// parts := strings.SplitN(msg, "|", 3)
		//获取对方用户名
		remotename := strings.Split(msg, "|")[1]
		if remotename == "" {
			this.SendMsg("消息格式不正确，请使用\"to|张三|消息内容\"格式.\n")
			return
		}
		//根据用户名得到 User 对象
		remoteUser, ok := this.server.Onlinemap[remotename]

		//根据用户名得到 User 对象
		if !ok {
			this.SendMsg("用户不在线.\n")
			return
		}

		//获取消息内容，通过对象的消息对象发送出去

		content := strings.Split(msg, "|")[2]
		if content == "" {
			this.SendMsg("无消息内容，请重发.\n")
			return
		}
		remoteUser.SendMsg(this.Name + "对您说:" + content + "\n")

	} else {
		this.server.BroadCast(this, msg)
	}
}

func (this *User) SendMsg(msg string) {
	this.conn.Write([]byte(msg))
}

// 监听当前user channel方法 一旦有消息，就发给客户端
func (this *User) ListenMessage() {
	for {
		msg := <-this.C
		this.conn.Write([]byte(msg + "\n"))
	}
}
