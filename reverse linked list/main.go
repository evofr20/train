package main

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func reverseList(head *ListNode) *ListNode {
	var prev *ListNode
	curr := head

	for curr != nil {
		next := curr.Next
		curr.Next = prev
		prev = curr
		curr = next
	}
	return prev
}

// Helper function to create a linked list from a slice
func createList(values []int) *ListNode {
	if len(values) == 0 {
		return nil
	}
	head := &ListNode{Val: values[0]}
	curr := head
	for i := 1; i < len(values); i++ {
		curr.Next = &ListNode{Val: values[i]}
		curr = curr.Next
	}
	return head
}

// Helper function to print a linked list
func printList(head *ListNode) {
	if head == nil {
		fmt.Println("Lista vacía")
		return
	}
	curr := head
	for curr != nil {
		fmt.Print(curr.Val)
		if curr.Next != nil {
			fmt.Print(" -> ")
		}
		curr = curr.Next
	}
	fmt.Println()
}

// Helper function to convert linked list to slice for comparison
func listToSlice(head *ListNode) []int {
	var result []int
	curr := head
	for curr != nil {
		result = append(result, curr.Val)
		curr = curr.Next
	}
	return result
}

func main() {
	fmt.Println("=== Prueba de reverseList ===")
	fmt.Println()

	// Test case 1: Lista normal
	fmt.Println("Test 1: Lista [1, 2, 3, 4, 5]")
	list1 := createList([]int{1, 2, 3, 4, 5})
	fmt.Print("Original: ")
	printList(list1)
	reversed1 := reverseList(list1)
	fmt.Print("Reversada: ")
	printList(reversed1)
	fmt.Println()

	// Test case 2: Lista con un solo elemento
	fmt.Println("Test 2: Lista [42]")
	list2 := createList([]int{42})
	fmt.Print("Original: ")
	printList(list2)
	reversed2 := reverseList(list2)
	fmt.Print("Reversada: ")
	printList(reversed2)
	fmt.Println()

	// Test case 3: Lista vacía
	fmt.Println("Test 3: Lista vacía")
	list3 := createList([]int{})
	fmt.Print("Original: ")
	printList(list3)
	reversed3 := reverseList(list3)
	fmt.Print("Reversada: ")
	printList(reversed3)
	fmt.Println()

	// Test case 4: Lista con dos elementos
	fmt.Println("Test 4: Lista [10, 20]")
	list4 := createList([]int{10, 20})
	fmt.Print("Original: ")
	printList(list4)
	reversed4 := reverseList(list4)
	fmt.Print("Reversada: ")
	printList(reversed4)
	fmt.Println()

	// Test case 5: Lista más larga
	fmt.Println("Test 5: Lista [5, 4, 3, 2, 1, 0]")
	list5 := createList([]int{5, 4, 3, 2, 1, 0})
	fmt.Print("Original: ")
	printList(list5)
	reversed5 := reverseList(list5)
	fmt.Print("Reversada: ")
	printList(reversed5)
}
