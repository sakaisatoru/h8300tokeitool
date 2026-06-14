package main

import (
	"bufio"
	"fmt"
	"github.com/sakaisatoru/preferences"
	"log"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const (
	PROJECTNAME string = "h8300tokeitool"
	readbufsize int    = 256
)

var (
	devicePico   string
	deviceArgs   string
	reportServer string
	reportPort   string
	mailto       string
)

// tcp client
type client struct {
	addr string
}

func newClient(addr string) *client {
	return &client{addr: addr}
}

func (c *client) send(b []byte) (string, error) {
	conn, err := net.Dial("tcp", c.addr)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	_, err = conn.Write(b)
	if err != nil {
		return "", err
	}

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		return "", err
	}

	return string(buf[:n]), nil
}

func usage() {
	fmt.Printf(
		"Usage : \n" +
			"  settime  unix秒を送る\n" +
			"  getinfo  計測情報を得る\n" +
			"  msgon    [string|nil] 文字列を送る\n" +
			"  msgoff   文字列の表示を止める\n" +
			"  showmode [fix|scroll] 表示モードを変更する\n" +
			"  report   サーバーに測定値を送る\n" +
			"  sendmail 計測情報をメールで送る\n")
}

func getinfo_bme280(f *os.File) (string, error) {
	_, err := f.Write([]byte{0x12, '\n'})
	if err != nil {
		return "", err
	}
	reader := bufio.NewReaderSize(f, readbufsize-1)
	return reader.ReadString('\n')
}

func main() {
	time.LoadLocation("Asia/Tokyo")

	// 設定ファイル読み込み
	cfg := preferences.New(PROJECTNAME)
	if fn, err := cfg.CheckConfigFile(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	if err := cfg.Load(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	if len(cfg.Item) < 1 {
		// 設定が空なので初期値を登録する
		cfg.Item["settings"] = make(map[string]any)
		cfg.Item["settings"]["device"] = "/dev/ttyUSB0"
		cfg.Item["settings"]["initialize"] = "5:0:8bc:0:3:1c:7f:15:4:0:1:0:11:13:1a:0:12:f:17:16:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0:0"

		cfg.Item["report"] = make(map[string]any)
		cfg.Item["report"]["server"] = "localhost"
		cfg.Item["report"]["port"] = 80

		cfg.Item["sendmail"] = make(map[string]any)
		cfg.Item["sendmail"]["mailto"] = ""

		if err := cfg.Save(); err != nil {
			fmt.Println(err)
		}
	}

	devicePort, _ := cfg.Item["settings"]["device"].(string)
	deviceArgs, _ := cfg.Item["settings"]["initialize"].(string)
	reportServer, _ := cfg.Item["report"]["server"].(string)
	reportPort, ok := cfg.Item["report"]["port"].(int)
	if ok {
		if reportPort > 0 {
			reportServer = reportServer + ":" + strconv.Itoa(reportPort)
		}
	}
	mailto, _ := cfg.Item["sendmail"]["mailto"].(string)

	// デバイスとの通信ポート準備
	f, err := os.OpenFile(devicePort, os.O_RDWR, 0666)
	if err != nil {
		log.Fatal(err)
		os.Exit(2)
	}
	defer f.Close()

	// 通信ポート初期化
	cmd := exec.Command("/usr/bin/stty", "-F", devicePort, deviceArgs)

	if err := cmd.Run(); err != nil {
		log.Fatal(err)
		os.Exit(2)
	}

	// コマンドライン引数に応じた処理
	if len(os.Args) >= 2 {
		var err error = nil
		switch os.Args[1] {
		case "settime":
			d := time.Since(time.Unix(0, 0)) / 1e9
			_, err = f.Write([]byte(
				fmt.Sprintf("%c%d\n", 0x11, int64(d))))
		case "getinfo":
			var s string
			s, err = getinfo_bme280(f)
			if err == nil {
				fmt.Printf(s)
			}
		case "msgon":
			var tmp []byte
			if len(os.Args) >= 3 {
				tmp = []byte(fmt.Sprintf("%c%s\n", 0x14, os.Args[2]))
			} else {
				tmp = []byte{0x14, '\n'}
			}
			_, err = f.Write(tmp)
		case "msgoff":
			_, err = f.Write([]byte{0x14, '\n'})
		case "showmode":
			var tmp []byte
			if len(os.Args) >= 3 {
				if os.Args[2] == "scroll" {
					tmp = []byte{0x13, 0x02, '\n'}
				} else if os.Args[2] == "fix" {
					tmp = []byte{0x13, 0x01, '\n'}
				}
				_, err = f.Write(tmp)
			}
		case "report":
			var s string
			s, err = getinfo_bme280(f)
			if err != nil {
				break
			}
			info := fmt.Sprintf("POST /log.py HTTP/1.1\n\nmessage=1 %s %s\n",
				time.Now().Format("2006-01-02 15:04:05"),
				s)
			c := newClient(reportServer)
			_, err = c.send([]byte(info))
		case "sendmail":
			var s string
			s, err = getinfo_bme280(f)
			if err != nil {
				break
			}
			i := strings.Split(s, " ")
			subj := fmt.Sprintf("室内の気温 %s 現在", time.Now().Format(time.DateTime))
			body := fmt.Sprintf("気温 %s℃\n湿度 %s%%\n気圧 %shPa\n", i[0][:4], i[2][:4], i[1][:6])
			if sendmail(mailto, subj, body) != nil {
				break
			}
		default:
			usage()
		}
		if err != nil {
			log.Fatal(err)
			os.Exit(3)
		}
	} else {
		usage()
	}
	os.Exit(0)
}
