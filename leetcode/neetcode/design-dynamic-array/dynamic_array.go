package main

type DynamicArray struct {
	elems []int
}

func NewDynamicArray(capacity int) *DynamicArray {
	elems := make([]int, 0, capacity)
	return &DynamicArray{elems: elems}
}

func (da *DynamicArray) Get(i int) int {
	if i >= len(da.elems) {
		panic("Out of bounds")
	}
	return da.elems[i]
}

func (da *DynamicArray) Set(i int, n int) {
	if i < cap(da.elems) {
		da.elems[i] = n
	}
}

func (da *DynamicArray) Pushback(n int) {
	// Not really required, size Go slices auto-enlarge the underlying array! But for the sake of the exercise..
	if len(da.elems) == cap(da.elems) {
		da.resize()
	}
	da.elems = append(da.elems, n)
}

func (da *DynamicArray) Popback() int {
	if len(da.elems) == 0 {
		panic("Array is empty")
	}
	ret := da.elems[len(da.elems)-1]
	da.elems = da.elems[:len(da.elems)-1]
	return ret
}

func (da *DynamicArray) resize() {
	newElems := make([]int, cap(da.elems), 2*cap(da.elems))
	copy(newElems, da.elems)
	da.elems = newElems
}

func (da *DynamicArray) GetSize() int {
	return len(da.elems)
}

func (da *DynamicArray) GetCapacity() int {
	return cap(da.elems)
}
