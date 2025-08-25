package main

import "mcWrapper/tcp"

func main() {
	client := tcp.Client{}

	client.Connect()

	go client.ReadData()

	client.WriteData()
}
