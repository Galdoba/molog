package main

import (
	"fmt"
	"os"
	"time"

	"github.com/Galdoba/molog"
	"github.com/Galdoba/molog/modules/asyncmod"
	"github.com/Galdoba/molog/modules/rotatemod"
)

func main() {
	f, _ := os.OpenFile("./testLog.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0666)
	logr, err := molog.New(
		molog.WithHandlerType(molog.HANDLER_JSON),
		molog.WithWriter("file", f),
		molog.WithModuleAsync(asyncmod.Config{
			Routines:    1,
			Buffer:      0,
			LogOverflow: false,
		}),
		molog.WithModuleRotate(rotatemod.Config{
			SizeMB:        0,
			AgeHours:      0,
			RecordsInFile: 10,
			OnSignalUP:    false,
			Archive: rotatemod.Archive{
				Directory:     "",
				FilePrefix:    "",
				FileSuffix:    "",
				FileExtention: ".bak",
			},
		}),
	)
	fmt.Println(err)
	logr.Info("log message")
	for i := 0; i < 15; i++ {
		logr.Info(fmt.Sprintf("message %d", i))
		time.Sleep(time.Millisecond * 300)
		fmt.Println(i)
	}
	logr.ToggleAsync(false)
	logr.Info("sync msg")

}
