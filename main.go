package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// go build -ldflags "-s -w"
// go build -ldflags "-H windowsgui -s -w"
func main() {
	for {
		application := "域名服务.exe"
		if IsExeRuning(application, application) {
			fmt.Println("进程存在")
		} else {
			cmd := exec.Command("cmd", "/c", "start", "/B", application)
			if err := cmd.Start(); err != nil {
				fmt.Println(err.Error())
			}
		}
		time.Sleep(15 * time.Second)
	}

}

// IsExeRuning : 程序是否运行，strKey:用于结果查找， strExeName:校验查找的是否是要寻找的进程
func IsExeRuning(strKey string, strExeName string) bool {
	buf := bytes.Buffer{}
	cmd := exec.Command("wmic", "process", "get", "name,executablepath")
	cmd.Stdout = &buf
	cmd.Run()

	cmd2 := exec.Command("findstr", strKey)
	cmd2.Stdin = &buf
	data, err := cmd2.CombinedOutput()
	if err != nil && err.Error() != "exit status 1" {
		//XBLog.LogF("ServerMonitor", "IsExeRuning CombinedOutput error, err:%s", err.Error())
		return false
	}

	// fmt.Println(string(data))
	strData := string(data)
	if strings.Contains(strData, strExeName) {
		return true
	} else {
		return false
	}
}
