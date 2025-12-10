package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
)

/*
func main() {
	inputFile := flag.String("i", "input.txt", "target input file")
	flag.Parse()

	file, err := os.Open(*inputFile)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	p1 := 0

	dial := 50

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		// fmt.Println(line)

		num, _ := strconv.Atoi(line[1:])
		// ex. L68 is basically the same as R32 so we can simplify the code by converting the code sequence to one direction
		if string(line[0]) == "L" {
			dial += (100 - num)
		} else {
			dial += num
		}



		// we then start from 50 and just keep adding and keeping track of each time the sum is a multiple of 100, which is equivalent to when the dial hits 0.
		if dial % 100 == 0 {
			p1++
		}
	}

	fmt.Println(p1)
}
*/

func main() {
	inputFile := flag.String("i", "input.txt", "target input file")
	flag.Parse()

	file, err := os.Open(*inputFile)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	
	p2 := 0
	dial := 50
	
	fmt.Println("start from dial:", dial)
	

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		num, _ := strconv.Atoi(line[1:])
		revs := num/100 // int truncation
		ticks := (num % 100)
		p2 += revs
		start_dial := dial

		if string(line[0]) == "L" { // left rotation towards 0 ex. L68, L168, L268
			dial -= ticks
			if dial < 0 {
				if start_dial != 0 {
					p2++
				}
				dial += 100
			} else if dial == 0 { // edge case for tick landing on 0
				p2++
			}
		} else { // right rotation towards 100 (0)
			dial += ticks
			if dial > 100 && start_dial != 0 {
				p2++
				dial -= 100
			} else if dial == 100 {
				p2++
				dial = 0
			}
		}

		fmt.Println(line, "-> ", dial, "[", revs, ticks, p2, "]")
	}
	
	fmt.Println("answer: " , p2)
}