package main

import (
	"flag"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/gateway"
)

func main() {
	configPath := flag.String("config", "config.yaml", "配置文件路径")
	flag.Parse()

	gateway.Run(*configPath)
}
