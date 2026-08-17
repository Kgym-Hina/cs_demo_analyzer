package ui

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const DefaultPassword = "6657UPUP"

type Mode string

const (
	LocalMode  Mode = "ui"
	RemoteMode Mode = "serve"
)

type Options struct {
	ListenAddr  string
	Password    string
	AuthEnabled bool
	OpenBrowser bool
}

func ParseOptions(args []string, output io.Writer, mode Mode) (Options, error) {
	listenDefault := "127.0.0.1:0"
	openBrowser := true
	if mode == RemoteMode {
		listenDefault = "127.0.0.1:8080"
		openBrowser = false
	}

	flagSet := flag.NewFlagSet(string(mode), flag.ContinueOnError)
	flagSet.SetOutput(output)
	listen := flagSet.String("listen", listenDefault, "监听地址，例如 127.0.0.1:8080")
	password := flagSet.String("password", "", "页面访问密码，默认读取 CS_ANALYZER_PASSWORD 或使用内置默认值")
	noAuth := flagSet.Bool("no-auth", false, "关闭页面访问认证")
	if err := flagSet.Parse(args); err != nil {
		return Options{}, err
	}
	if flagSet.NArg() > 0 {
		return Options{}, fmt.Errorf("%s 不接受位置参数", mode)
	}
	if strings.TrimSpace(*listen) == "" {
		return Options{}, fmt.Errorf("--listen 不能为空")
	}

	configuredPassword := strings.TrimSpace(*password)
	if configuredPassword == "" {
		configuredPassword = strings.TrimSpace(os.Getenv("CS_ANALYZER_PASSWORD"))
	}
	if configuredPassword == "" {
		configuredPassword = DefaultPassword
	}

	return Options{
		ListenAddr:  strings.TrimSpace(*listen),
		Password:    configuredPassword,
		AuthEnabled: !*noAuth,
		OpenBrowser: openBrowser,
	}, nil
}
