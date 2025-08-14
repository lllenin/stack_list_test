package main

import (
	"fmt"
)

func main() {
	fmt.Println("===Task 1===")
	task1()
	fmt.Println()
	fmt.Println("===Task 2===")
	task2()
}

func task1() {
	var stack []string

	push(&stack, "!")
	push(&stack, "world")
	push(&stack, "Hello ")

	for len(stack) > 0 {
		if v, ok := peek(stack); ok {
			fmt.Print(v)
		}
		_, _ = pop(&stack)
	}
}

func push(stack *[]string, value string) {
	*stack = append(*stack, value)
}

func pop(stack *[]string) (string, bool) {
	if len(*stack) == 0 {
		return "", false
	}
	n := len(*stack) - 1
	value := (*stack)[n]
	(*stack)[n] = ""
	*stack = (*stack)[:n]
	return value, true
}

func peek(stack []string) (string, bool) {
	if len(stack) == 0 {
		return "", false
	}
	return stack[len(stack)-1], true
}

func task2() {
	list := &DoublyLinkedList{}

	list.Append("первый")
	list.Append("второй")
	list.Append("третий")

	fmt.Println("Двусвязный список после добавления элементов:")
	list.Print()

	list.Prepend("нулевой")
	fmt.Println("\nПосле добавления в начало:")
	list.Print()

	list.InsertAfter("второй", "вставленный")
	fmt.Println("\nПосле вставки после 'второй':")
	list.Print()

	list.Delete("второй")
	fmt.Println("\nПосле удаления 'второй':")
	list.Print()

	fmt.Println("\nСписок в обратном порядке:")
	list.PrintReverse()
}

type Node struct {
	Data string
	Prev *Node
	Next *Node
}

type DoublyLinkedList struct {
	Head *Node
	Tail *Node
}

func (list *DoublyLinkedList) Append(data string) {
	newNode := &Node{Data: data}

	if list.Head == nil {
		list.Head = newNode
		list.Tail = newNode
	} else {
		newNode.Prev = list.Tail
		list.Tail.Next = newNode
		list.Tail = newNode
	}
}

func (list *DoublyLinkedList) Prepend(data string) {
	newNode := &Node{Data: data}

	if list.Head == nil {
		list.Head = newNode
		list.Tail = newNode
	} else {
		newNode.Next = list.Head
		list.Head.Prev = newNode
		list.Head = newNode
	}
}

func (list *DoublyLinkedList) InsertAfter(targetData, newData string) bool {
	current := list.Head

	for current != nil {
		if current.Data == targetData {
			newNode := &Node{Data: newData}

			newNode.Next = current.Next
			newNode.Prev = current

			if current.Next != nil {
				current.Next.Prev = newNode
			} else {
				list.Tail = newNode
			}

			current.Next = newNode
			return true
		}
		current = current.Next
	}
	return false
}

func (list *DoublyLinkedList) Delete(data string) bool {
	current := list.Head

	for current != nil {
		if current.Data == data {
			if current.Prev != nil {
				current.Prev.Next = current.Next
			} else {
				list.Head = current.Next
			}

			if current.Next != nil {
				current.Next.Prev = current.Prev
			} else {
				list.Tail = current.Prev
			}

			return true
		}
		current = current.Next
	}
	return false
}

func (list *DoublyLinkedList) Print() {
	current := list.Head
	for current != nil {
		fmt.Printf("%s ", current.Data)
		current = current.Next
	}
	fmt.Println()
}

func (list *DoublyLinkedList) PrintReverse() {
	current := list.Tail
	for current != nil {
		fmt.Printf("%s ", current.Data)
		current = current.Prev
	}
	fmt.Println()
}
