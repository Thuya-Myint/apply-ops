package main

import (
	"log"

	"github.com/Thuya-Myint/apply-ops/internal/config"
	"github.com/Thuya-Myint/apply-ops/internal/router"
)


func main(){
	cfg :=config.Load()
	r :=router.Setup()
	log.Printf("ApplyOps API running on :%s", cfg.Port)
	if err :=r.Run(":"+ cfg.Port); err!=nil{
		log.Fatal(err)
	}
}