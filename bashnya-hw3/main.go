package main

import "fmt"

type SearchTree struct {
	val   int
	left  *SearchTree
	right *SearchTree
}

func (s *SearchTree) findMin() *SearchTree {
	cur := s
	for cur.left != nil {
		cur = cur.left
	}
	return cur
}

func (s *SearchTree) Insert(v int) {
	if s == nil {
		return
	}

	if v > s.val {
		if s.right == nil {
			s.right = &SearchTree{v, nil, nil}
		} else {
			s.right.Insert(v)
		}
	} else if v < s.val {
		if s.left == nil {
			s.left = &SearchTree{v, nil, nil}
		} else {
			s.left.Insert(v)
		}
	}
}

func (s *SearchTree) Find(v int) bool {
	if s == nil {
		return false
	}

	if v > s.val {
		return s.right.Find(v)
	} else if v < s.val {
		return s.left.Find(v)
	}
	return true
}

func (s *SearchTree) Remove(v int) {
	if s == nil {
		return
	}

	if v == s.val {
		// является листом дерева
		if s.left == nil && s.right == nil {
			*s = SearchTree{}
			return
		}

		// если имеет одну дочернюю ветку
		if s.left == nil || s.right == nil {
			if s.left == nil {
				s.val = s.right.val
				s.right = s.right.right
				s.left = s.right.left
			} else if s.right == nil {
				s.val = s.left.val
				s.right = s.left.right
				s.left = s.left.left
			}
			return
		}

		// Имеет две дочерние ветки
		// Находим элемент несильно
		// превышающий удаяемый
		list := s.right.findMin()
		s.val = list.val
		*list = SearchTree{}
	}

	if v < s.val {
		s.left.Remove(v)
	} else if v > s.val {
		s.right.Remove(v)
	}
}

func (s *SearchTree) Depth() int {
	if s == nil {
		return 0
	}
	return max(s.left.Depth(), s.right.Depth()) + 1
}

func printInOrder(s *SearchTree) {
	if s == nil {
		return
	}
	printInOrder(s.left)
	if !(s.left == nil && s.right == nil && s.val == 0) {
		fmt.Print(s.val, " ")
	}
	printInOrder(s.right)
}

func main() {
	// создаём дерево и вставляем значения
	root := &SearchTree{val: 10}
	values := []int{5, 15, 3, 7, 12, 18}
	for _, v := range values {
		root.Insert(v)
	}
	fmt.Println("Исходное дерево (in-order):")
	printInOrder(root)
	fmt.Println()

	// проверяем поиск
	fmt.Println("Найти 7:", root.Find(7))
	fmt.Println("Найти 20:", root.Find(20))

	// удаляем элемент
	fmt.Println("\nУдаляем 5...")
	root.Remove(5)
	fmt.Println("После удаления 5 (in-order):")
	printInOrder(root)
	fmt.Println()

	// добавляем ещё
	fmt.Println("\nДобавляем 6...")
	root.Insert(6)
	printInOrder(root)
	fmt.Println()

	// глубина дерева
	fmt.Println("\nГлубина дерева:", root.Depth())
}
