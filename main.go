package main

import (
	"encoding/base64"
	"flag"
	"fmt"

	"github.com/onixldlc/dns-resolver/dns"
)

func main() {
	address := flag.String("host", "", "The UDP server host and port")
	message := flag.String("msg", "", "The message to send to the UDP server in base64 encoding")

	isbuild := flag.Bool("build", false, "Build a DNS query message for the given domain")
	domain := flag.String("domain", "", "The domain to query")
	ID := flag.Uint("id", 0x241a, "custom ID")

	flag.Parse()

	if *isbuild {
		fmt.Println("Entering build mode...")
		if *domain == "" {
			fmt.Println("The -domain flag is required when -build is set.")
			return
		}

		msg, err := dns.CreateMessage(*domain)
		msg.Header.SetID(uint16(*ID))
		if err != nil {
			fmt.Println("Error creating DNS message:", err)
			return
		}
		msg_bytes := msg.ToBytes()
		encoded_msg := base64.StdEncoding.EncodeToString(msg_bytes)
		fmt.Println("Base64 encoded DNS query message:")
		fmt.Println(encoded_msg)
		return
	}

	if *address == "" || *message == "" {
		fmt.Println("Both -host and -msg flags are required.")
		return
	}
	fmt.Println("Entering send mode...")

	msg_bytes, err := base64.StdEncoding.DecodeString(*message)
	if err != nil {
		fmt.Println("Error decoding base64 message:", err)
		return
	}
	printQueryDetails(*message)

	response, err := sendUDPMessage(msg_bytes, *address)
	if err != nil {
		fmt.Println("Error sending UDP message:", err)
		return
	}

	fmt.Println("Response from server:")
	printDetails(response)
}
