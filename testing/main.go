package main

import (
	"fmt"
	"os"
	"time"

	"github.com/Galdoba/molog"
)

func main() {
	f, _ := os.OpenFile("./testLog.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0666)
	logr, err := molog.New(
		molog.WithHandlerType(molog.HANDLER_JSON),
		molog.WithWriter("file", f),
	)
	fmt.Println(err)
	logr.Info("log message")
	for i := range 15 {
		logr.Info(fmt.Sprintf("message %d", i))
		time.Sleep(time.Millisecond * 300)
		fmt.Println(i)
	}
	logr.ToggleAsync(false)
	logr.Info("sync msg")

}
