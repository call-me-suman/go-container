package main

import (
	"os"

	"github.com/go-container/internal/container"
	"github.com/go-container/internal/logger"
)

func  init()  {
	if len(os.Args)>1 && os.Args[1] == "child"{
		log := logger.New(logger.InfoLevel)
		if err:= container.RunChild(log,os.Args[2:]);err != nil{
			log.Fatal("child process Failed","error",err)
		}
		os.Exit(0)
	}
	
}