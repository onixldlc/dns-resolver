package main

import (
	"encoding/base64"
	"fmt"
	"net"
)

func sendUDPMessage(message []byte, address string) ([]byte, error) {
	conn, err := net.Dial("udp", address)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	_, err = conn.Write(message)
	if err != nil {
		return nil, err
	}

	buffer := make([]byte, 4096)
	n, err := conn.Read(buffer)
	if err != nil {
		return nil, err
	}

	return buffer[:n], nil
}

func print_hex(data []byte) {
	for i, b := range data {
		fmt.Printf("%02x", b)
		if (i+1)%2 == 0 {
			fmt.Printf(" | ")
		}
		if (i+1)%16 == 0 {
			fmt.Println()
		}
	}
	if len(data)%32 != 0 {
		fmt.Println()
	}
}

func decodeDomainName(data []byte) string {
	var result string
	i := 0
	for i < len(data) && data[i] != 0 {
		length := int(data[i])
		if length == 0 {
			break
		}
		if i > 0 {
			result += "."
		}
		i++
		result += string(data[i : i+length])
		i += length
	}
	return result
}

func printQueryDetails(message string) {
	msg_bytes, err := base64.StdEncoding.DecodeString(message)
	if err != nil {
		fmt.Println("Error decoding base64 message:", err)
		return
	}
	printDetails(msg_bytes)
}

func printDetails(data []byte) {
	fmt.Println("message decoded:")
	fmt.Println("	header:")
	fmt.Println("		ID: ", fmt.Sprintf("0x%04x", data[0:2]))
	fmt.Println("		Flags: ", fmt.Sprintf("0x%04x", data[2:4]))
	fmt.Println("		  - QR:		", (data[2]&0x80)>>7)
	fmt.Println("		  - Opcode:	", (data[2]&0x78)>>3)
	fmt.Println("		  - AA:		", (data[2]&0x04)>>2)
	fmt.Println("		  - TC:		", (data[2]&0x02)>>1)
	fmt.Println("		  - RD:		", (data[2] & 0x01))
	fmt.Println("		  - RA:		", (data[3]&0x80)>>7)
	fmt.Println("		  - Z:		", (data[3]&0x70)>>4)
	fmt.Println("		  - Rcode:	", (data[3] & 0x0F))
	fmt.Println("		QDcount: ", fmt.Sprintf("0x%04x", data[4:6]))
	fmt.Println("		ANcount: ", fmt.Sprintf("0x%04x", data[6:8]))
	fmt.Println("		NScount: ", fmt.Sprintf("0x%04x", data[8:10]))
	fmt.Println("		ARcount: ", fmt.Sprintf("0x%04x", data[10:12]))

	// print out questions if exist
	var QDcount uint16 = uint16(data[4])<<8 | uint16(data[5])
	if QDcount > 0 {
		fmt.Println("	queries:")
		for i := 0; i < int(QDcount); i++ {
			fmt.Println("		QNAME: ", decodeDomainName(data[12:len(data)-4]))
			fmt.Println("		  - QTYPE:	", fmt.Sprintf("0x%04x", data[len(data)-4:len(data)-2]))
			fmt.Println("		  - QCLASS:	", fmt.Sprintf("0x%04x", data[len(data)-2:]))
		}
	}

	var ANcount uint16 = uint16(data[6])<<8 | uint16(data[7])
	if ANcount > 0 {
		fmt.Println("	answer:")
		for i := 0; i < int(ANcount); i++ {
			fmt.Println("		RNAME: ", decodeDomainName(data[12:len(data)-10]))
			fmt.Println("		  - RTYPE:		", fmt.Sprintf("0x%04x", data[len(data)-10:len(data)-8]))
			fmt.Println("		  - RCLASS:		", fmt.Sprintf("0x%04x", data[len(data)-8:len(data)-6]))
			fmt.Println("		  - RDLENGTH:		", fmt.Sprintf("0x%04x", data[len(data)-6:len(data)-4]))
			fmt.Println("		  - RDATA:		", fmt.Sprintf("%v", data[len(data)-4:]))
			fmt.Println("		  - RDATA (decoded):	", net.IP(data[len(data)-4:]).String())
		}
	}
	fmt.Println("message bytes:")
	print_hex(data)

	fmt.Println("")
	fmt.Println("")
	fmt.Println("")
}
