package main

import "fmt"


func FindIntersection(slice1, slice2 []int) (bool, []int) {
    set := make(map[int]bool)
    for _, num := range slice1 {
        set[num] = true
    }
    
    var intersection []int
    foundSet := make(map[int]bool) 
    
    for _, num := range slice2 {
        if set[num] && !foundSet[num] {
            intersection = append(intersection, num)
            foundSet[num] = true
        }
    }
    
    hasIntersection := len(intersection) > 0
    return hasIntersection, intersection
}

func main() {
    a := []int{65, 3, 58, 678, 64}
    b := []int{64, 2, 3, 43}
    
    hasIntersection, intersection := FindIntersection(a, b)
    
    fmt.Printf("Slice a: %v\n", a)
    fmt.Printf("Slice b: %v\n", b)
    fmt.Printf("Has intersection: %t\n", hasIntersection)
    fmt.Printf("Common elements: %v\n", intersection)
}