package main

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/Galdoba/molog"
)

func main() {
	// _, _ := os.OpenFile("./testLog.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0666)
	logr, err := molog.New(
		molog.WithCustomHandler(slog.NewMultiHandler(
			slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
				AddSource: false,
				Level:     slog.LevelDebug,
			}),
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
				AddSource: false,
				Level:     slog.LevelDebug,
			}),
		)),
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
