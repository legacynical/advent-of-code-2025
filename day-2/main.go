
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	// "strconv"
)

func main() {
	inputFile := flag.String("i", "input.txt", "target input file")
	flag.Parse()

	file, err := os.Open(*inputFile)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)

		
	}

}


