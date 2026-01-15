// internal/server/http.go
// 思路：
// Server 需要一个 Done 通道，用来告诉主程序：“任务结束了（或者出错了），该退出了”。
// Server 需要知道要分享哪个文件。
package server

import (
	"context"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

type FileServer struct {
	FilePath string
	Port     string
	Done     chan struct{} // 用于通知 main 函数退出的通道
	server   *http.Server  // 保存原生 server 实例以便调用 Shutdown
	once     sync.Once
}

func (s *FileServer) CloseOnce() {
	s.once.Do(func() {
		close(s.Done)
	})
}

func NewFileServer(path string, port string) *FileServer {
	router := http.NewServeMux()

	// 初始文件系统
	s := &FileServer{}
	s.FilePath = path
	s.Port = port
	s.Done = make(chan struct{})
	s.server = &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	fileInfo, err := os.Stat(path)
	if err != nil {
		log.Printf("❌ 文件不存在或无法访问: %v", err)
		return s
	}

	if fileInfo.IsDir() {
		router.Handle("/", http.HandlerFunc(s.serveFolderHandler))
	} else {
		router.Handle("/", http.HandlerFunc(s.serveFileHandler))
	}

	return s
}

func (s *FileServer) Start() error {
	// 启动 http.ListenAndServe
	// 注意：要在 goroutine 里启动，否则会阻塞后续逻辑
	go func() {
		if err := s.server.ListenAndServe(); err != http.ErrServerClosed {
			log.Printf("HTTP server ListenAndServe error: %v", err)
			s.CloseOnce()
		}
	}()
	return nil
}

func (s *FileServer) Stop() error {
	// 调用 s.server.Shutdown()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if err := s.server.Shutdown(ctx); err != nil {
		log.Printf("HTTP server Shutdown error: %v", err)
		return err
	}
	return nil
}
