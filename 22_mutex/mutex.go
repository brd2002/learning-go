package main

import "fmt"
type post struct {
	views int
}
func (p *post) incrementViews() {
	p.views++
}
func main () {
	myPost := &post{views: 0}
	myPost.incrementViews()
	myPost.incrementViews()
	myPost.incrementViews()
	myPost.incrementViews()
	myPost.incrementViews()
	
	fmt.Println(myPost.views)
}