package main

type Code int

const (
	SuccessCode Code = 0
	ErrorCode   Code = 1
)

func (c Code) getMsg() string {
	switch c {
	case SuccessCode:
		return "成功"
	case ErrorCode:
		return "失败"
	default:
		return "未知"
	}
}

func main() {
	println(SuccessCode.getMsg())
	println(ErrorCode.getMsg())
}
