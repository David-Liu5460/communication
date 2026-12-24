package message

// 定义一些消息类型常量
const (
	LoginMesType            = "LoginMes"
	LoginResMesType         = "LoginResMes"
	RegisterMesType         = "RegisterMes"
	RegisterResMesType      = "RegisterResMes"
	NotifyUserStatusMesType = "NotifyUserStatusMes"
	SmsMesType              = "SmsMes"
)

// 用户状态
const (
	UserOnline = iota
	UserOffline
	UserBusyStatus
)

// 消息结构体
type Message struct {
	Type string `json:"type"` // 消息类型
	Data string `json:"data"` // 消息内容
}

// 登录消息
type LoginMes struct {
	UserId   int    `json:"userId"`
	UserPwd  string `json:"userPwd"`
	UserName string `json:"userName"`
}

// 登录响应消息
type LoginResMes struct {
	Code    int    `json:"code"` // 返回状态码 500 表示该用户未注册，403 表示密码错误
	UsersId []int  // 增加字段，保存用户id的切片
	Error   string `json:"error"`
}

// 注册消息
type RegisterMes struct {
	User User `json:"user"`
}

// 注册响应消息
type RegisterResMes struct {
	Code  int    `json:"code"`
	Error string `json:"error"`
}

// 为了配合服务器端推送用户状态变化的消息
type NotifyUserStatusMes struct {
	UserId int `json:"userId"` // 用户id
	Status int `json:"status"` // 用户的状态
}

// 增加一个SmsMes //发送的消息
type SmsMes struct {
	Content string `json:"content"` // 内容
	User           // 匿名结构体，继承
}
