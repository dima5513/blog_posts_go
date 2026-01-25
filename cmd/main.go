package main

import (
	"log"

	"github.com/dima5513/posts-blog/internal/config"
)

func main() {

	if err := config.InitConfig(); err != nil {
		log.Fatal("load envs with failed: ", err)
	}

}
