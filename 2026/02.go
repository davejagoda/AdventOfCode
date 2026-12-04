/*
   go run 02.go 02example.txt
   go run 02.go 02.txt
*/

package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("need exactly one argument: a filename")
	}
	dat, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	distance := 0
	m := []byte{'r', 'o', 'y', 'g', 'b', 'v'}
	for _, c := range dat {
		if c == '\n' {
			break
		}
		distance += 1
		for m[distance%6] != c {
			distance += 1
		}
	}
	fmt.Printf("Part 1: %d\n", distance)
	distance = 0
	furthest := []byte{'r', 'v', 'b', 'g', 'y', 'o'}
	for _, f := range furthest {
		for _, c := range dat {
			if c == f {
				distance += 1
				for m[distance%6] != c {
					distance += 1
				}
			}
		}
	}
	fmt.Printf("Part 2: %d\n", distance)
}
