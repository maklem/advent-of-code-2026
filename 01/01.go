package main
import (
    "bufio"
    "fmt"
    "os"
    "sort"
    "strconv"
)

func main() {
    myfile, err := os.Open("input.txt")
    if err != nil {
        fmt.Println("Error opening file:", err)
        return
    }
    defer myfile.Close()

    counts := make(map[int]int)

    scanner := bufio.NewScanner(myfile)  //scan the contents of a file and print line by line
    for scanner.Scan() {
        line := scanner.Text()

	num, err := strconv.Atoi(line)
	if err != nil {
		continue
	}
	counts[num] += 1
    }

    if err := scanner.Err(); err != nil {
        fmt.Println("Error reading from file:", err) //print error if scanning is not done properly
    }

    type Entry struct {
	    name int
	    count int
    }

    var counts_list []Entry

    for k,v := range counts {
	counts_list = append(counts_list, Entry{k,v})
    }

    sort.Slice(counts_list, func(i, j int) bool {
	    return counts_list[i].count > counts_list[j].count
    })

    fmt.Println(counts_list[0])
    fmt.Println(counts_list[1])
    fmt.Println(counts_list[2])

    result_a := counts_list[0].name * counts_list[1].name * counts_list[2].name

    fmt.Println("Result 01-A: ", result_a)

    l := len(counts_list)

    result_b := counts_list[l-1].name * counts_list[l-2].name * counts_list[l-3].name

    fmt.Println("Result 01-B: ", result_b)
}
