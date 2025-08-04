package main

import (
	"fmt"
	"slices"
)

func main() {
     // uninitialized slice is nil
     // var nums []int
    // fmt.Println(nums) 
    // var nums = make([]int,2)
    // nums = append(nums, 10)
    // fmt.Println(cap(nums))
    
    // slice operator
    // var nums = []int{1,2,3}
    // fmt.Println(nums[0:3])
    var nums1 = []int{1,2,3}
    fmt.Println(nums1[0:3])
    var nums2 = []int{4,5,6}
    fmt.Println(nums2[0:3])
    fmt.Println(slices.Equal(nums1, nums2))
}
