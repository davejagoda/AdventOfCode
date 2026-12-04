/*
   go run 01.go 01example.txt
   go run 01.go 01.txt
*/

package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"sort"
	"strconv"
)

// from https://groups.google.com/g/golang-nuts/c/FT7cjmcL7gw
// A data structure to hold a key/value pair.
type Pair struct {
	Key   string
	Value int
}

// A slice of Pairs that implements sort.Interface to sort by Value.
type PairList []Pair

func (p PairList) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }
func (p PairList) Len() int           { return len(p) }
func (p PairList) Less(i, j int) bool { return p[i].Value < p[j].Value }

// A function to turn a map into a PairList, then sort and return it.
func sortMapByValue(m map[string]int) PairList {
	p := make(PairList, len(m))
	i := 0
	for k, v := range m {
		p[i] = Pair{k, v}
		i++
	}
	sort.Sort(p)
	return p
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("need exactly one argument: a filename")
	}
	hash := make(map[string]int)
	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if err != nil {
			log.Fatal(err)
		}
		hash[line]++
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	pairlist := sortMapByValue(hash)
	var product, count int
	fmt.Printf("Part 1: ")
	product = 1
	count = 0
	for _, pair := range slices.Backward(pairlist) {
		count++
		i, err := strconv.Atoi(pair.Key)
		if err != nil {
			log.Fatal(err)
		}
		product *= i
		if count > 2 {
			break
		}
	}
	fmt.Println(product)
	fmt.Printf("Part 2: ")
	product = 1
	count = 0
	for _, pair := range pairlist {
		count++
		i, err := strconv.Atoi(pair.Key)
		if err != nil {
			log.Fatal(err)
		}
		product *= i
		if count > 2 {
			break
		}
	}
	fmt.Println(product)
}
