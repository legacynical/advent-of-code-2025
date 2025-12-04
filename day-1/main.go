package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
)

func main() {
	inputFile := flag.String("i", "input.txt", "target input file")
	flag.Parse()

	file, err := os.Open(*inputFile)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	answer := 0
	dial := 50

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)

		num, _ := strconv.Atoi(line[1:])
		// L68 is basically the same as R32 so we can simplify the code by converting the code sequence to one direction
		if string(line[0]) == "L" {
			dial += (100 - num)
		} else {
			dial += num
		}

		// we then start from 50 and just keep adding and keeping track of each time the sum is a multiple of 100, which is equivalent to when the dial hits 0.
		if dial % 100 == 0 {
			answer++
		}
	}

	fmt.Println(answer)
}


