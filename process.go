package main

import (
	"fmt"
	"io"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/retrixe/octyne/renderer"
)

// Process defines a process running in octyne.
type Process struct {
	ServerConfigMutex sync.RWMutex
	ServerConfig
	Name           string
	CommandMutex   sync.RWMutex
	Renderer       renderer.ProcessRenderer
	Handle         renderer.Handle
	stopRequested  atomic.Bool
	Online         atomic.Int32 // 0 for offline, 1 for online, 2 for failure
	Output         *io.PipeReader
	Input          *io.PipeWriter
	Stdin          io.WriteCloser
	Crashes        atomic.Int32
	Uptime         atomic.Int64
	ToDelete       atomic.Bool
}

func (process *Process) rendererSpec() renderer.Spec {
	process.ServerConfigMutex.RLock()
	defer process.ServerConfigMutex.RUnlock()
	return renderer.Spec{
		Name:          process.Name,
		Directory:     process.Directory,
		Command:       process.Command,
		Image:         process.EffectiveImage(),
		CPULimit:      process.CPULimit,
		MemLimit:      process.MemLimit,
		RestartPolicy: process.EffectiveRestartPolicy(),
		MaxRestarts:   process.EffectiveMaxRestarts(),
	}
}

func (process *Process) ensureRenderer() error {
	if process.Renderer != nil {
		return nil
	}
	r, err := renderer.For(process.EffectiveRenderer())
	if err != nil {
		return err
	}
	process.Renderer = r
	return nil
}

// CreateProcess creates and runs a process.
func CreateProcess(name string, config ServerConfig, connector *Connector) *Process {
	output, input := io.Pipe()
	process := &Process{
		Name:         name,
		ServerConfig: config,
		Output:       output,
		Input:        input,
	}
	if err := process.ensureRenderer(); err != nil {
		log.Println("Failed to initialize renderer for server " + name + ": " + err.Error())
		process.Online.Store(2)
		connector.AddProcess(process)
		return process
	}
	spec := process.rendererSpec()
	if handle, ok := process.Renderer.Adopt(spec); ok {
		stdin, err := process.Renderer.Attach(handle, process.Input)
		process.CommandMutex.Lock()
		process.Handle = handle
		process.Stdin = stdin
		process.CommandMutex.Unlock()
		if err != nil {
			log.Println("Failed to attach to adopted server " + name + ": " + err.Error())
			process.Online.Store(2)
		} else {
			info.Println("Adopted server " + name)
			process.SendConsoleOutput("[Octyne] Adopted server " + name)
			process.Online.Store(1)
			process.Uptime.Store(handle.StartedAt().UnixNano())
			go process.MonitorProcess(connector)
		}
	} else if config.Enabled {
		process.StartProcess(connector) // skipcq GSC-G104
	}
	connector.AddProcess(process)
	return process
}

// StartProcess starts the process.
func (process *Process) StartProcess(connector *Connector) error {
	name := process.Name
	info.Println("Starting process (" + name + ")")
	if err := process.ensureRenderer(); err != nil {
		log.Println("Failed to start server " + name + ": " + err.Error())
		process.Online.Store(2)
		return err
	}
	// rendererSpec takes the config lock itself. Do not hold it across Start/Attach:
	// RWMutex is not reentrant, and those calls can block for seconds.
	spec := process.rendererSpec()
	handle, err := process.Renderer.Start(spec)
	process.Online.Store(2)
	if err != nil {
		log.Println("Failed to start server " + name + "! The following error occured: " + err.Error())
		return err
	}
	stdin, err := process.Renderer.Attach(handle, process.Input)
	if err != nil {
		log.Println("Failed to attach to server " + name + "! " + err.Error())
		return err
	}
	process.CommandMutex.Lock()
	process.Handle = handle
	process.Stdin = stdin
	process.CommandMutex.Unlock()
	info.Println("Started server " + name)
	process.SendConsoleOutput("[Octyne] Started server " + name)
	process.Online.Store(1)
	process.Uptime.Store(handle.StartedAt().UnixNano())
	go process.MonitorProcess(connector)
	return nil
}

// StopProcess stops the process with SIGTERM.
func (process *Process) StopProcess() {
	info.Println("Stopping server " + process.Name)
	process.SendConsoleOutput("[Octyne] Stopping server " + process.Name)
	process.stopRequested.Store(true)
	process.CommandMutex.RLock()
	defer process.CommandMutex.RUnlock()
	if process.Renderer != nil && process.Handle != nil {
		process.Renderer.Stop(process.Handle) // skipcq: GSC-G104
	}
}

// KillProcess stops the process.
func (process *Process) KillProcess() {
	info.Println("Killing server " + process.Name)
	process.SendConsoleOutput("[Octyne] Killing server " + process.Name)
	process.stopRequested.Store(true)
	process.CommandMutex.RLock()
	defer process.CommandMutex.RUnlock()
	if process.Renderer != nil && process.Handle != nil {
		process.Renderer.Kill(process.Handle) // skipcq: GSC-G104
	}
	process.Online.Store(0)
}

// SendCommand sends an input to stdin of the process.
func (process *Process) SendCommand(command string) {
	process.CommandMutex.RLock()
	defer process.CommandMutex.RUnlock()
	if process.Stdin != nil {
		fmt.Fprintln(process.Stdin, command)
	}
}

// SendConsoleOutput sends console output to the stdout of the process.
func (process *Process) SendConsoleOutput(command string) {
	go fmt.Fprintln(process.Input, command) // skipcq: GO-E1007
}

// MonitorProcess monitors the process and automatically marks it as offline/online.
func (process *Process) MonitorProcess(connector *Connector) error {
	defer (func() {
		if e := recover(); e != nil {
			log.Println(e) // skipcq GO-S0904
		}
	})()
	process.CommandMutex.RLock()
	handle := process.Handle
	process.CommandMutex.RUnlock()
	if handle == nil {
		return nil
	}
	exitCode, err := handle.Wait()
	rendererName := process.EffectiveRenderer()
	policy := process.EffectiveRestartPolicy()
	maxRestarts := process.EffectiveMaxRestarts()
	stopRequested := process.stopRequested.Swap(false)

	if process.ToDelete.Load() {
		process.SendConsoleOutput("[Octyne] Server " + process.Name + " was marked for deletion, " +
			"stopped/crashed, and has now been removed.")
		if proc, loaded := connector.Processes.LoadAndDelete(process.Name); loaded {
			<-time.After(5 * time.Second)
			proc.Clients.Range(func(connection chan interface{}, _ string) bool {
				connection <- nil
				return true
			})
			proc.Clients.Clear()
		}
		return err
	}

	cleanStop := stopRequested || exitCode == 0 || exitCode == 130 || exitCode == 143
	if cleanStop {
		process.Online.Store(0)
		process.Uptime.Store(0)
		process.Crashes.Store(0)
		info.Println("Server " + process.Name + " has stopped.")
		process.SendConsoleOutput("[Octyne] Server " + process.Name + " has stopped.")
		if !stopRequested && rendererName == "integrated" && policy == "always" {
			process.SendConsoleOutput("[Octyne] Restarting server " + process.Name + " due to restart policy.")
			go process.StartProcess(connector)
		}
		return err
	}

	process.Online.Store(2)
	process.Uptime.Store(0)
	crashes := process.Crashes.Add(1)
	process.SendConsoleOutput("[Octyne] Server " + process.Name + " has crashed!")
	info.Println("Server " + process.Name + " has crashed!")
	if rendererName == "docker" || rendererName == "systemd" {
		return err
	}
	if policy == "no" {
		return err
	}
	if policy == "always" || (policy == "on-failure" && crashes <= int32(maxRestarts)) {
		process.SendConsoleOutput("[Octyne] Restarting server " + process.Name + " due to restart policy.")
		go process.StartProcess(connector)
	}
	return err
}