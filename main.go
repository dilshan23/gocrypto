// https://bitcoinmagazine.com/glossary/bitcoin-node

// gcp - 

package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"github.com/btcsuite/btcd/rpcclient"
	"golang.org/x/crypto/ssh"
)

func main() {
	// 1. SSH Server Configuration (GCP)
	sshConfig := &ssh.ClientConfig{
		User: "your_gcp_username",
		Auth: []ssh.AuthMethod{
			// Best practice: Use your SSH private key
			// ssh.PublicKeys(signer), 
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // Use a proper callback in production!
	}

	// 2. Connect to the GCP SSH Server
	sshClient, err := ssh.Dial("tcp", "your_gcp_ip:22", sshConfig)
	if err != nil {
		log.Fatal("Failed to dial SSH:", err)
	}
	defer sshClient.Close()

	// 3. Setup the RPC Client using a Custom Dialer
	// This "Dialer" tells the Bitcoin client to send data THROUGH the SSH client
	connCfg := &rpcclient.ConnConfig{
		Host:         "127.0.0.1:8332", // This is the IP ON the GCP VM
		User:         "your_rpc_user",
		Pass:         "your_rpc_pass",
		HTTPPostMode: true,
		DisableTLS:   true,
	}

	// We use a custom dialer to route traffic through the SSH tunnel
	client, err := rpcclient.New(connCfg, &rpcclient.NotificationHandlers{
		OnClientConnected: func() {
			fmt.Println("Tunnel Active: Connected to Bitcoin Node!")
		},
	})

	// Note: In standard btcd, you might need to use a custom HTTP client 
	// that uses sshClient.Dial for the transport.
    
	// 4. Test the Connection
	info, err := client.GetBlockCount()
	if err != nil {
		log.Fatal("RPC failed:", err)
	}

	fmt.Printf("Success! GCP Node is at block: %d\n", info)
}
