// this approach is kind of brute force, but it will work for this problem.
// we can try to optimize it later (which i will probably do in a future day, but not today)
// right now i'm just trying to solve the aoc and i don't have much time)

package main

import (
	"bufio"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	f, err := os.OpenFile("day01/input", os.O_RDONLY, 0644)
	if err != nil {
		log.Fatalf("couldn't open day01/input file: %v", err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)

	counter := make(map[int]int)

	for scanner.Scan() {
		line := scanner.Text()
		s := strings.TrimSpace(line)
		if s == "" {
			continue
		}
		num, err := strconv.Atoi(s)
		if err != nil {
			log.Fatalf("couldn't parse int: %v", err)
		}
		err = scanner.Err()
		if err != nil {
			log.Fatalf("scanner error: %v", err)
		}
		counter[num]++
	}

	if len(counter) < 3 {
		log.Fatalf("not enough unique ids to solve problem, count: %v", len(counter))
	}

	// thsi right here, I'm not really proud of it. it works, but it's not that elegant
	// i will think about some better approach for this maybe in-between my school breaks,
	// man i really have very little time to write thsi stuff while in school
	// those comments are not professional at all lol, if someone is really reading this, hi there
	// i just hope i went back to it and improved whatever needed to be improved, we'll see
	i1 := 0
	i2 := 1
	i3 := 2
	for k, v := range counter {
		if v > counter[i1] {
			i3 = i2
			i2 = i1
			i1 = k
			continue
		}
		if v > counter[i2] {
			i3 = i2
			i2 = k
			continue
		}
		if v > counter[i3] {
			i3 = k
		}
	}

	mul := i1 * i2 * i3
	log.Printf("product of top 3 ids: %v", mul)
}
