/*
	{
	    "problem_name": "Apply Discount Every n Orders",
	    "category": "Design / Direct-Address Table",
	    "time_complexity": "O(M) -> O(P) constructor + O(M) per GetBill() with O(1) array indexing and zero modulo.",
	    "space_complexity": "O(1) -> Fixed [201]int array embedded directly in the struct. Absolute zero heap allocations."
	}
*/
package main

type Cashier struct {
	n              int
	count          int
	discountFactor float64
	prices         [201]int // HFT Trick 1: Direct-address table bypassing map[int]int hashing & GC overhead
}

func Constructor(n int, discount int, products []int, prices []int) Cashier {
	c := Cashier{
		n:              n,
		discountFactor: float64(100-discount) / 100.0, // HFT Trick 2: Precompute multiplier once
	}
	for i, id := range products {
		c.prices[id] = prices[i]
	}
	return c
}

func (this *Cashier) GetBill(product []int, amount []int) float64 {
	// Keep accumulation in pure integer arithmetic; convert to float64 only once at return
	total := 0
	for i, id := range product {
		total += this.prices[id] * amount[i]
	}

	// HFT Trick 3: Modulo-free counter reset
	this.count++
	if this.count == this.n {
		this.count = 0
		return float64(total) * this.discountFactor
	}

	return float64(total)
}
