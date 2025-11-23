package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
)

type Config struct {
	ServerAddress    string `json:"ServerAddress"`
	MaxArrayElements int    `json:"MaxArrayElements"`
	EnableLogging    bool   `json:"EnableLogging"`
	NumberofClients  int    `json:"NumberofClients"`
}

func LoadConfiguration(filePath string) (Config, error) {
	var config Config
	file, err := os.Open(filePath)
	if err != nil {
		return config, err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&config)
	return config, err
}

func main() {
	cfg, _ := LoadConfiguration("../config.json")

	addr := cfg.ServerAddress

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		fmt.Println("Eroare la conectare:", err)
		os.Exit(1)
	}
	defer conn.Close()

	stdin := bufio.NewReader(os.Stdin)
	fmt.Print("Introduceti numele: ")
	nameLine, _ := stdin.ReadString('\n')
	name := strings.TrimSpace(nameLine)

	serverReader := bufio.NewReader(conn)

	//trimitem numele la conectare
	if _, err := conn.Write([]byte(name + "\n")); err != nil {
		fmt.Println("Eroare la trimiterea numelui:", err)
		os.Exit(1)
	}

	initialResp, err := serverReader.ReadString('\n')
	if err != nil {
		fmt.Println("Conexiune inchisa de server.")
		os.Exit(0)
	}
	initialResp = strings.TrimSpace(initialResp)

	if initialResp == "OK" {
		if cfg.EnableLogging {
			fmt.Println("Conexiune realizata cu succes!")
		}
	}

	for {
		line, _ := stdin.ReadString('\n')

		line = strings.TrimSpace(line)

		conn.Write([]byte(line + "\n")) //trimitem datele la server

		resp, _ := serverReader.ReadString('\n') //citim raspunsul de la server

		if cfg.EnableLogging {
			fmt.Printf("Client %s a primit raspunsul: %s\n", name, strings.TrimSpace(resp))
		} else {
			fmt.Println(strings.TrimSpace(resp))
		}
	}
}
