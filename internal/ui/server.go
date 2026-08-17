package ui

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	jsonexport "github.com/Kgym-Hina/cs_demo_analyzer/internal/export/json"
	textexport "github.com/Kgym-Hina/cs_demo_analyzer/internal/export/text"
	"github.com/Kgym-Hina/cs_demo_analyzer/internal/parser"
)

const maxDemoBytes = int64(1 << 30)

//go:embed web/*
var webAssets embed.FS

type analysisResponse struct {
	FileName string         `json:"file_name"`
	Map      string         `json:"map"`
	Rounds   int            `json:"rounds"`
	Warnings []string       `json:"warnings,omitempty"`
	Options  parser.Options `json:"options"`
	JSON     string         `json:"json"`
	Text     string         `json:"text"`
}

type errorResponse struct {
	Error string `json:"error"`
}

// Run starts the UI server and blocks until the process is stopped.
func Run(output io.Writer, options Options) error {
	listener, err := net.Listen("tcp", options.ListenAddr)
	if err != nil {
		return fmt.Errorf("start UI listener: %w", err)
	}

	address := "http://" + listener.Addr().String()
	server := &http.Server{
		Handler:           newHandler(options),
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       5 * time.Minute,
		MaxHeaderBytes:    1 << 20,
	}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.Serve(listener)
	}()
	fmt.Fprintf(output, "CS2 Demo Analyzer UI: %s\n", address)
	if options.AuthEnabled {
		fmt.Fprintln(output, "页面认证已启用")
	} else {
		fmt.Fprintln(output, "页面认证已关闭")
	}
	if options.OpenBrowser {
		openBrowser(address)
	}

	err = <-serverErrors
	if err == http.ErrServerClosed {
		return nil
	}
	return fmt.Errorf("run UI server: %w", err)
}

func newHandler(options Options) http.Handler {
	assets, err := fs.Sub(webAssets, "web")
	if err != nil {
		panic(fmt.Sprintf("load UI assets: %v", err))
	}

	mux := http.NewServeMux()
	auth := newAuthManager(options)
	mux.HandleFunc("/api/session", auth.handleSession)
	mux.HandleFunc("/api/login", auth.handleLogin)
	mux.HandleFunc("/api/logout", auth.handleLogout)
	mux.Handle("/api/analyze", auth.require(http.HandlerFunc(handleAnalyze)))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "只支持 GET 请求")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.Handle("/", http.FileServer(http.FS(assets)))
	return mux
}

func handleAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "只支持 POST 请求")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxDemoBytes)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "无法读取上传的 Demo 文件")
		return
	}

	upload, header, err := r.FormFile("demo")
	if err != nil {
		writeError(w, http.StatusBadRequest, "请选择一个 .dem 文件")
		return
	}
	defer upload.Close()

	fileName := filepath.Base(header.Filename)
	if !strings.EqualFold(filepath.Ext(fileName), ".dem") {
		writeError(w, http.StatusBadRequest, "只支持 .dem 文件")
		return
	}

	options, err := optionsFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	temporary, err := os.CreateTemp("", "cs-analyzer-ui-*.dem")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "无法创建临时文件")
		return
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)

	if _, err := io.Copy(temporary, upload); err != nil {
		temporary.Close()
		writeError(w, http.StatusBadRequest, "上传 Demo 失败")
		return
	}
	if err := temporary.Close(); err != nil {
		writeError(w, http.StatusInternalServerError, "保存 Demo 失败")
		return
	}

	match, err := parser.AnalyzeWithOptions(temporaryPath, options)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, userFacingError(err))
		return
	}
	match.SourceFile = fileName

	jsonText, err := jsonexport.Render(match)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "生成 JSON 失败")
		return
	}

	writeJSON(w, http.StatusOK, analysisResponse{
		FileName: fileName,
		Map:      match.Map,
		Rounds:   len(match.Rounds),
		Warnings: match.Warnings,
		Options:  options,
		JSON:     jsonText,
		Text:     textexport.Render(match),
	})
}

func optionsFromRequest(r *http.Request) (parser.Options, error) {
	options := parser.DefaultOptions()
	for field, target := range map[string]*int{
		"window_seconds":          &options.WindowSeconds,
		"sample_interval_seconds": &options.SampleIntervalSeconds,
	} {
		value := strings.TrimSpace(r.FormValue(field))
		if value == "" {
			continue
		}
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return parser.Options{}, fmt.Errorf("%s 必须是整数", field)
		}
		*target = parsed
	}
	if err := options.Validate(); err != nil {
		return parser.Options{}, err
	}
	return options, nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func userFacingError(err error) string {
	message := strings.TrimSpace(err.Error())
	if message == "" {
		return "Demo 解析失败"
	}
	return message
}

func openBrowser(address string) {
	var command string
	var args []string
	switch runtime.GOOS {
	case "darwin":
		command = "open"
		args = []string{address}
	case "windows":
		command = "rundll32"
		args = []string{"url.dll,FileProtocolHandler", address}
	default:
		command = "xdg-open"
		args = []string{address}
	}
	_ = exec.Command(command, args...).Start()
}
