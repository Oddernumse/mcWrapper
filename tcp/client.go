package tcp

import (
	"log"
	"net"
)

const (
	HOST = "127.0.0.1"
	PORT = "34461"
	TYPE = "tcp"
)

type Client struct {
	conn *net.TCPConn
}

func (client *Client) Connect() {
	tcpServer, err := net.ResolveTCPAddr(TYPE, HOST+":"+PORT)
	if err != nil {
		log.Fatal("Failed To Resolve Address")
	}

	conn, err := net.DialTCP(TYPE, nil, tcpServer)
	if err != nil {
		log.Fatal("Dial Failed")
	}

	client.conn = conn
}

func (client Client) WriteData() {
	_, err := client.conn.Write([]byte{})
	if err != nil {
		println("Failed To Write Data")
	}
}

func (client Client) ReadData() {
	received := make([]byte, 1024)
	_, err := client.conn.Read(received)
	if err != nil {
		println("Failed To Receive Data")
	}

	println(string(received))
}

func (client Client) Listen() {
	listener, err := net.Listen(TYPE, ":"+PORT)
	if err != nil {
		log.Fatal("Failed to create listener")
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal("Failed To Accept Connection")
		}
	}
}
