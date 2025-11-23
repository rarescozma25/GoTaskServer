package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
)

var (
	number_of_clients int        //cati clienti sunt conectati in momentul respectiv
	mutex             sync.Mutex //pentru a proteja accesul la number_of_clients (deoarece mai multe gorutine il pot modifica simultan)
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

	ln, _ := net.Listen("tcp", addr)

	defer ln.Close()
	if cfg.EnableLogging {
		fmt.Println("Serverul a pornit pe", addr)
	}

	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println("Eroare la acceptarea conexiunii:", err)
			continue
		}

		mutex.Lock()
		if number_of_clients >= cfg.NumberofClients {
			mutex.Unlock()
			conn.Close()
			if cfg.EnableLogging {
				fmt.Println("Refuzat client nou. Limita de clienti atinsa.")
			}
			continue
		}
		number_of_clients++
		mutex.Unlock()

		go handleConnection(conn, cfg)
	}

}

func handleConnection(conn net.Conn, cfg Config) {
	defer func() {
		conn.Close()
		mutex.Lock()
		number_of_clients--
		mutex.Unlock()
	}()
	reader := bufio.NewReader(conn)

	client_name, _ := reader.ReadString('\n')
	client_name = strings.TrimSpace(client_name)
	if cfg.EnableLogging {
		fmt.Printf("Client %s conectat. Clienti activi: %d\n", client_name, number_of_clients)
	}
	conn.Write([]byte("OK\n"))

	for {
		message, err := reader.ReadString('\n')
		if err != nil { //clientul s-a deconectat, imi dau seama dupa eroare
			if cfg.EnableLogging {
				fmt.Printf("Clientul %s s-a deconectat. Clienti activi: %d\n", client_name, number_of_clients-1)
			}
			return
		}
		data := strings.TrimSpace(message)
		verif_string := strings.ReplaceAll(data, " ", "")
		verif_string_parts := strings.Split(verif_string, ",")
		fmt.Print(len(verif_string_parts))
		if len(verif_string_parts) > cfg.MaxArrayElements {
			resp := "Mesajul pe care l-ai trimis depaseste dimeniunea maxima. " + "Aceasta este de: " + strconv.Itoa(cfg.MaxArrayElements) + "\n"
			conn.Write([]byte(resp))

			if cfg.EnableLogging {
				fmt.Printf("Server trimite %q catre client %s\n", strings.TrimSpace(resp), client_name)
			}
			continue

		}

		tokens := strings.SplitN(data, " ", 2)
		if cfg.EnableLogging {
			fmt.Printf("Client %s a facut request cu datele: %s\n", client_name, data)
			fmt.Println("Server a primit requestul.")
			fmt.Println("Server proceseaza datele.")
		}

		var resp string
		switch tokens[0] {
		case "1":
			words := strings.Split(tokens[1], ", ")
			out := problema1(words)

			resp = "Raspuns P1: " + strings.Join(out, ", ") + "\n"
		case "2":
			words := strings.Split(tokens[1], ", ")
			count := problema2(words)

			resp = "Raspuns P2: " + strconv.Itoa(count) + "\n"
		case "3":
			nums := strings.Split(tokens[1], ", ")
			var intNums []int
			for _, str := range nums {
				num, _ := strconv.Atoi(strings.TrimSpace(str))
				intNums = append(intNums, num)
			}
			sum := problema3(intNums)

			resp = "Raspuns P3: " + strconv.Itoa(sum) + "\n"
		case "4":
			fmt.Print(tokens[1])
			nums := strings.Split(tokens[1], ", ")
			a, _ := strconv.Atoi(nums[0])
			b, _ := strconv.Atoi(nums[1])
			n, _ := strconv.Atoi(nums[2])
			var intNums []int
			for i, str := range nums {
				if i < 3 {
					continue
				}
				num, _ := strconv.Atoi(strings.TrimSpace(str))
				intNums = append(intNums, num)
			}
			avg := problema4(a, b, n, intNums)
			resp = "Raspuns P4: " + fmt.Sprintf("%.2f", avg) + "\n"
		case "5":
			nums := strings.Split(tokens[1], ", ")
			binaryNums := problema5(nums)
			//numerele binare vreau sa le afisez cu , intre ele
			resp = "Raspuns P5: " + strings.Join(binaryNums, ", ") + "\n"
		case "6": //suma numerelor formate prin dublarea prime cifre ex 12
			nums := strings.Split(tokens[1], ", ")
			var intNums []int
			for _, str := range nums {
				num, _ := strconv.Atoi(strings.TrimSpace(str))
				intNums = append(intNums, num)
			}
			resp = "Raspuns P6: " + strconv.Itoa(problema6(intNums)) + "\n"
		case "7": //cmmdc ex 10
			strs := strings.Split(tokens[1], ", ")
			var intNums []int
			for _, str := range strs {
				num, err := strconv.Atoi((strings.TrimSpace(str)))
				if err == nil {
					intNums = append(intNums, num)
				}
			}

			resp = "Raspuns P7: " + strconv.Itoa(problema7(intNums)) + "\n"

		case "8": //nr de cifre ale numerelor prime ex 8
			strs := strings.Split(tokens[1], ", ")
			var intNums []int
			for _, str := range strs {
				num, err := strconv.Atoi((strings.TrimSpace(str)))
				if err == nil {
					intNums = append(intNums, num)
				}
				resp = "Raspuns P8: " + strconv.Itoa(problema8(intNums)) + "\n"
			}

		default:
			resp = "Raspuns: Numar problema necunoscut: " + data + "\n"
		}

		conn.Write([]byte(resp))

		if cfg.EnableLogging {
			fmt.Printf("Server trimite %q catre client %s\n", strings.TrimSpace(resp), client_name)
		}
	}
}

func problema1(input []string) []string {
	print(input)
	stringLength := len(input[0])
	arrayLength := len(input)
	output := make([]string, stringLength)
	for i := 0; i < stringLength; i++ {
		for j := 0; j < arrayLength; j++ {
			output[i] += string(input[j][i]) //conversie la string, deoarece input[j][i] este o runa
		}
	}
	print("output:", output)
	return output
}

func problema2(input []string) int {
	count := 0
	for _, str := range input {
		cur := ""
		for i := 0; i < len(str); i++ {
			ch := str[i]
			if ch >= '0' && ch <= '9' {
				cur += string(ch)
			}
		}
		if cur != "" {
			num, _ := strconv.Atoi(cur)
			sqrt := math.Sqrt(float64(num))
			if sqrt*sqrt == float64(num) {
				count++
			}
		}
	}
	return count
}

func problema3(input []int) int {
	sum := 0
	for _, num := range input {
		ogl := oglindit(num)
		sum += ogl
	}
	return sum
}

func oglindit(num int) int {
	ogl := 0
	for num > 0 {
		cif := num % 10
		ogl = ogl*10 + cif
		num = num / 10
	}
	return ogl
}

func problema4(a, b, n int, input []int) float32 {
	sum := 0
	nums_number := 0
	for _, num := range input {
		if sumcif(num) >= a && sumcif(num) <= b {
			sum += num
			nums_number++
		}
	}
	if nums_number == 0 {
		return 0
	}
	return float32(sum) / float32(nums_number)
}

func sumcif(num int) int {
	sum := 0
	for num > 0 {
		cif := num % 10
		sum += cif
		num = num / 10
	}
	return sum
}

func problema5(input []string) []string {
	var result []string
	for _, str := range input {
		if binaryString(str) {
			num, _ := strconv.ParseInt(str, 2, 64)
			result = append(result, strconv.Itoa(int(num)))
		}
	}
	return result
}

func binaryString(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != '0' && s[i] != '1' {
			return false
		}
	}
	return true
}

func problema6(input []int) int { //dublarea primei cif a fiecarui numar
	var sum int
	for _, num := range input {
		str := strconv.Itoa(num)

		str = string(str[0]) + str

		newNum, _ := strconv.Atoi(str)
		sum += newNum
	}
	return sum
}

func problema7(input []int) int {
	var res = input[0]
	for i := 1; i < len(input); i++ {
		res = cmmdc(res, input[i])
	}
	return res

}

func cmmdc(a int, b int) int {
	var r int
	for b != 0 {
		r = a % b
		a = b
		b = r
	}
	return a
}

func problema8(input []int) int {
	nr_cif := 0
	for _, num := range input {
		if esteprim(num) {
			nr_cif = nr_cif + nrCif(num)

		}

	}
	return nr_cif
}

func esteprim(n int) bool {
	for d := 2; d*d <= n; d++ {
		if n%d == 0 {
			return false
		}
	}
	return true
}

func nrCif(n int) int {
	nr_cif := 0
	for n > 0 {
		nr_cif = nr_cif + 1
		n = n / 10
	}
	return nr_cif
}
