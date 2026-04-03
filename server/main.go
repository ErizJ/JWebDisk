package main

import (
	"fmt"
	"os"

	"cloudpan/config"
	_ "cloudpan/pkg/db"
	_ "cloudpan/pkg/storage"
	"cloudpan/router"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Get()

	gin.SetMode(cfg.Server.Mode)
	r := gin.Default()

	// 确保临时目录存在
	os.MkdirAll(cfg.Upload.TempDir, 0755)

	router.Setup(r)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	fmt.Printf("CloudPan server starting on %s\n", addr)
	if err := r.Run(addr); err != nil {
		panic(err)
	}
}
