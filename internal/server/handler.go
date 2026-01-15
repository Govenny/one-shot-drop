package server

import (
	"archive/zip"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func (s *FileServer) serveFileHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("🔍 收到下载请求: %s %s", r.Method, r.URL.Path)
	log.Printf("📁 准备发送文件: %s", s.FilePath)

	// 检查文件是否存在
	fileInfo, err := os.Stat(s.FilePath)
	if err != nil {
		log.Printf("❌ 文件不存在或无法访问: %v", err)
		http.Error(w, "文件不存在", http.StatusNotFound)
		return
	}

	// 设置下载头
	fileName := filepath.Base(s.FilePath)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", fileName))
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", fileInfo.Size()))

	// 发送文件
	log.Printf("📤 开始发送文件内容...")
	startTime := time.Now()

	http.ServeFile(w, r, s.FilePath)

	duration := time.Since(startTime)
	log.Printf("✅ 文件发送完成: 耗时=%v", duration)

	// 缓存刷新
	go func() {
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		s.CloseOnce()
	}()
}

func (s *FileServer) serveFolderHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("🔍 收到下载请求: %s %s", r.Method, r.URL.Path)
	log.Printf("📁 准备发送文件: %s", s.FilePath)

	fileName := filepath.Base(s.FilePath) + ".zip"
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", fileName))

	// 管道魔法：pr 是读取端 (ResponseWriter)，pw 是写入端 (zip.Writer)
	pr, pw := io.Pipe()

	go func() {
		defer pw.Close() // 写完一定要关，否则读取端会一直等

		zw := zip.NewWriter(pw) // zip 往管道里写
		defer zw.Close()

		// 遍历文件夹
		filepath.Walk(s.FilePath, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}

			// 跳过目录（Walk 会自动递归进入子目录）
			if info.IsDir() {
				return nil
			}

			// 创建 ZIP 文件头
			header, err := zip.FileInfoHeader(info)
			if err != nil {
				return err
			}

			// 设置相对路径（相对于根目录）
			relPath, err := filepath.Rel(s.FilePath, path)
			if err != nil {
				return err
			}
			header.Name = relPath

			// 在 ZIP 中创建文件条目, 返回写入器
			writer, err := zw.CreateHeader(header)
			if err != nil {
				return err
			}

			// 打开源文件并复制内容
			file, err := os.Open(path)
			if err != nil {
				return err
			}
			defer file.Close()

			_, err = io.Copy(writer, file)
			return err
		})
	}()

	// 主线程：把管道读取端的数据，拷贝给 HTTP 响应
	io.Copy(w, pr)

	// 发送完毕，通知销毁
	close(s.Done)

}
