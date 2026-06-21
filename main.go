package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
)

//go:embed index.html
var content embed.FS

func main() {
	port := flag.Int("port", 7384, "HTTP服务端口")
	dbPath := flag.String("db", "studio.db", "SQLite数据库文件路径")
	flag.Parse()

	if err := InitDB(*dbPath); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer CloseDB()
	log.Printf("数据库已连接: %s", *dbPath)

	mux := http.NewServeMux()

	RegisterRoutes(mux)

	subFS, err := fs.Sub(content, ".")
	if err != nil {
		log.Fatalf("静态资源加载失败: %v", err)
	}
	mux.Handle("/", http.FileServer(http.FS(subFS)))

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("壁画工作室管理系统已启动: http://localhost:%d", *port)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
