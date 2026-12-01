//go:build !windows

package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
)

func listenConfigReload(connector *Connector) {
	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)
	go func() {
		for range hup {
			if cfg, err := ReadConfig(); err != nil {
				log.Println("An error occurred while attempting to read config! " + err.Error())
			} else {
				connector.UpdateConfig(&cfg)
				info.Println("Config reloaded successfully!")
			}
		}
	}()
}