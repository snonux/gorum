package client

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"net"

	"codeberg.org/snonux/gorum/internal/vote"
)

func tcpClientRun(ctx context.Context, node string, ch <-chan vote.Vote) error {
	conn, err := net.Dial("tcp", node)
	if err != nil {
		return err
	}
	defer conn.Close()

	for {
		votes, ok := <-ch
		if !ok {
			return fmt.Errorf("channel closed - breaking tcpClientRun loop")
		}

		message, err := votes.ToJSON()
		if err != nil {
			return err
		}

		log.Println("tcpclient: sending", message, "to node", node)

		bytes := []byte(fmt.Sprintf("%s\n", message))
		_, err = conn.Write(bytes)
		if err != nil {
			return err
		}

		response, err := ioutil.ReadAll(conn)
		if err != nil {
			return err
		}

		log.Println("tcpclient: received", string(response), "from node", node)
	}
}
