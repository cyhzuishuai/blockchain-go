package main

import (
	"time"

	"github.com/cyhzuishuai/blockchain-go/network"
)

func main() {

	trLocal := network.NewLocalTransport("local")
	trRemote := network.NewLocalTransport("remote")
	trLocal.Connect(trRemote)
	trRemote.Connect(trLocal)

	go func() {
		for {
			trRemote.SendMessage(trLocal.Addr(), []byte("Hello from local to remote"))
			time.Sleep(time.Second * 2)
		}

	}()

	opts := network.ServerOpts{
		Transports: []network.Transport{trLocal, trRemote},
	}
	server := network.NewServer(opts)
	server.Start()
}
