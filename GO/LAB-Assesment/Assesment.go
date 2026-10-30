package main

import "fmt"

type Item struct {
	ID       int
	Name     string
	Quantity int
	Price    float64
}

var items []Item

func AddItem(item Item) {
	items = append(items, item)
}

func UpdateItem(id int, name string, quantity int, price float64) {
	for i := range items {
		if items[i].ID == id {
			items[i].Name = name
			items[i].Quantity = quantity
			items[i].Price = price
			return
		}
	}
}

func RemoveItem(id int) {
	for i, item := range items {
		if item.ID == id {
			items = append(items[:i], items[i+1:]...)
			return
		}
	}
}

func DisplayItems() {
	fmt.Println("\nInventory Items:")
	for _, item := range items {
		fmt.Printf("ID: %d, Name: %s, Quantity: %d, Price: %.2f\n", item.ID, item.Name, item.Quantity, item.Price)

	}
}

type Summary struct {
	ItemCount  int
	TotalValue float64
}

func CalcSummary(data []Item, ch chan Summary) {
	summary := Summary{}

	for _, item := range data {
		summary.ItemCount++
		summary.TotalValue += float64(item.Quantity) * item.Price
	}

	ch <- summary
}

func main() {
	AddItem(Item{1, "Laptop", 5, 50000})
	AddItem(Item{2, "Mouse", 10, 500})
	AddItem(Item{3, "Keyboard", 4, 1500})

	DisplayItems()

	UpdateItem(2, "Wireless Mouse", 8, 800)
	fmt.Println("\nAfter Update:")
	DisplayItems()

	RemoveItem(3)
	fmt.Println("\nAfter Remove:")
	DisplayItems()

	ch := make(chan Summary)
	go CalcSummary(items, ch)

	summary := <-ch

	fmt.Println("\nInventory Summary:")
	fmt.Println("Total Items:", summary.ItemCount)
	fmt.Printf("Total Inventory Value: %.2f\n", summary.TotalValue)

}
