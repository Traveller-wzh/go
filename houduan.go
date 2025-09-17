package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"regexp" //验证手机号格式
	"strconv"
	"time"
)

// PhoneNumber 验证手机号格式
func PhoneNumber(phone string) bool {
	matched, _ := regexp.MatchString(`^1[3-9]\d{9}$`, phone)
	return matched
}

// 创建全局变量
var users = make(map[string]*UserRecord)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("请输入手机号: ")
	scanner.Scan()
	phone := scanner.Text()

	// 验证手机号格式
	if !PhoneNumber(phone) {
		fmt.Println("手机号格式错误")
		return
	}

	// 初始化或获取用户记录
	user := getUser(phone)
	for {
		fmt.Print("请选择操作 (1:使用验证码登录, 2:获取验证码): ")
		scanner.Scan()
		option := scanner.Text()

		switch option {
		case "1":
			fmt.Print("请输入验证码: ")
			scanner.Scan()
			code := scanner.Text() //检测输入

			if login(phone, code) {
				fmt.Println("登录成功")
				return
			} else {
				fmt.Println("登录失败，验证码错误或已过期")
			}
		case "2":
			if code, err := sendCode(user); err != nil {
				fmt.Println("发送失败:", err)
			} else {
				fmt.Printf("验证码已发送: %s (有效期5分钟)\n", code)
			}
		default:
			fmt.Println("未知操作")
			return
		}
	}
}

// UserRecord 验证记录
type UserRecord struct {
	Phone        string    //存储手机号码
	Code         string    //存储当前有效验证码
	SendTime     time.Time //计算验证码有效期和限制获取频率
	SendCount    int       //记录当日发送次数
	LastSendDate string    //记录最后一次发送验证码的日期 格式: YYYY-MM-DD
}

// 获取用户记录
// 从users中查找指定的手机号，如果存在，则返回对应的用户记录指针；如果不存在，则创建一个新的UserRecord，并存入users中
func getUser(phone string) *UserRecord {
	if user, exists := users[phone]; exists {
		return user
	}
	//若没有用户， 创建新用户记录
	user := &UserRecord{
		Phone:     phone,
		SendCount: 0,
	}
	users[phone] = user
	return user
}

// 发送验证码
func sendCode(user *UserRecord) (string, error) {
	now := time.Now()
	today := now.Format("2006-01-02")

	// 检查是否在60秒内发送过
	if !user.SendTime.IsZero() && now.Sub(user.SendTime) < 60*time.Second {
		return "", fmt.Errorf("操作过于频繁，请60秒后再试")
	}

	// 检查是否是新的一天
	if user.LastSendDate != today {
		user.SendCount = 0
		user.LastSendDate = today
	}

	// 检查当日发送次数
	if user.SendCount >= 5 {
		return "", fmt.Errorf("今日发送次数已达上限(5次)")
	}

	// 生成6位随机验证码
	code := generateCode()

	// 更新用户记录
	user.Code = code
	user.SendTime = now
	user.SendCount++

	return code, nil
}

// 生成6位随机验证码
func generateCode() string {
	rand.Seed(time.Now().UnixNano())
	code := ""
	for i := 0; i < 6; i++ {
		code += strconv.Itoa(rand.Intn(10))
	}
	return code
}

// 使用验证码登录
func login(phone, inputCode string) bool {
	user, exists := users[phone]
	if !exists {
		return false
	}

	// 检查验证码是否匹配且在有效期内（5分钟）
	if user.Code == inputCode && time.Since(user.SendTime) <= 5*time.Minute {
		// 登录成功后使验证码失效
		user.Code = ""
		return true
	}

	return false
}
