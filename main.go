package main

import (
	"fmt"
	"slices"
	"sync"
)

type SparseSet[T any] struct {
    Items []T
	Indices map[int]int
}

func NewSparseSet[T any]() SparseSet[T] {
	return SparseSet[T]{ Items: make([]T, 0), Indices: make(map[int]int) }
}

func (this SparseSet[T]) RealAt(index int) int {
	return this.Indices[index]
}

func (this SparseSet[T]) At(index int) T {
	return this.Items[this.RealAt(index)]
}

func (this *SparseSet[T]) Insert(index int, item T) {
	this.Indices[index] = len(this.Items)
	this.Items = append(this.Items, item)
}

func (this *SparseSet[T]) Remove(index int) {
	realIndex := this.RealAt(index)
	this.Items = slices.Delete(this.Items, realIndex, realIndex + 1)
	delete(this.Indices, index)

	for k, v := range this.Indices {
		if v < realIndex {
			continue
		}

		this.Indices[k] -= 1
	}
}

func main2() {
	items := NewSparseSet[int]()
	a := 42
	b := 5
	c := 67

	items.Insert(a, 420)
	items.Insert(b, 69)
	items.Insert(c, 67)

	fmt.Printf("%v\n", items)
	fmt.Printf("%v\n", items.At(a))
	fmt.Printf("%v\n", items.At(b))
	fmt.Printf("%v\n", items.At(c))

	items.Remove(b)
	fmt.Printf("%v\n", items)
	fmt.Printf("%v\n", items.At(a))
	// fmt.Printf("%v\n", items.At(b))
	fmt.Printf("%v\n", items.At(c))
}

func main() {
	n := 10

	msg := make(chan int)

    var wg sync.WaitGroup

	wg.Add(n)

	for i := range n {
		go func() {
			defer wg.Done()
			fmt.Printf("[%d] -> %d\n", i, <- msg)
		}()
	}

	// for i := range n {
	// 	go func() {
	// 		msg <- i
	// 	}()
	// }


	wg.Wait()
	println("done :)")
}
