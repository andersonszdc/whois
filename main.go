package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Usage: whois <domain>")
		return
	}

	arg := os.Args[1]

	resp, err := http.Get("https://www.iana.org/whois?q=" + arg)

	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading body:", err)
		return
	}

	re := regexp.MustCompile("(?s)<pre>(.*?)</pre>")
	match := re.FindStringSubmatch(string(body))

	if len(match) <= 1 {
		fmt.Println("No information found")
	}

	if len(match) > 1 {
		fmt.Println(match[1])
	} else {
		fmt.Println("No information found")
	}
}
