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
	
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		num, _ := strconv.Atoi(line[1:])
		revs := num/100 // int truncation
		ticks := (num % 100)
		p2 += revs
		
		fmt.Println(line)
		fmt.Println("from dial:", dial)


		if string(line[0]) == "L" { // left rotation towards 0 ex. L68, L168, L268
			switch {
				case dial < ticks: // will cross 0
					p2++
					fmt.Println("crossed +1")
					dial += (100 - ticks)
				case dial == ticks: // will land on 0
					p2++
					fmt.Println("landed +1")
					dial = 0
				case dial > ticks: // will not cross 0
					dial -= ticks
			} 

		} else { // right rotation towards 99 ex. R92
			switch {
				case (100 - dial) < ticks: // will cross 0 
					p2++
					fmt.Println("crossed +1")
					dial -= (100 - ticks)
				case (100 - dial) == ticks: // will land on 0
					p2++
					dial = 0
					fmt.Println("landed +1")
				case (100 - dial) > ticks: // will not cross 0
					dial += ticks
			} 
		}
		fmt.Println("to dial:", dial)
	}
	
	fmt.Println("answer: " , p2)
}