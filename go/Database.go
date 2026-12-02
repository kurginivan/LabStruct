package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Container struct {
	kind  byte
	array Array
	list  List
	stack Stack
	queue Queue
	tree  *AVLNode
}
type Database map[string]*Container

func newContainer(kind byte) (*Container, error) {
	if !strings.ContainsRune("MFLSQT", rune(kind)) {
		return nil, fmt.Errorf("unknown type")
	}
	return &Container{kind: kind, list: List{doubly: kind == 'L'}}, nil
}
func (c *Container) Values(reverse bool) []string {
	switch c.kind {
	case 'M':
		return c.array.data[:c.array.size]
	case 'F', 'L':
		return c.list.Values(reverse)
	case 'S':
		out := []string{}
		for p := c.stack.top; p != nil; p = p.next {
			out = append(out, p.value)
		}
		return out
	case 'Q':
		out := []string{}
		for p := c.queue.head; p != nil; p = p.next {
			out = append(out, p.value)
		}
		return out
	default:
		return nil // Для дерева не используется
	}
}
func number(s string) (int, error) {
	v, e := strconv.ParseInt(s, 10, 32)
	return int(v), e
}
func validName(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}
func load(path string) (Database, error) {
	db := Database{}
	f, e := os.Open(path)
	if os.IsNotExist(e) {
		return db, nil
	}
	if e != nil {
		return nil, e
	}
	defer f.Close()
	r := bufio.NewReader(f)
	header, e := r.ReadString('\n')
	if e != nil || header != "LABSTRUCT 1\n" {
		return nil, fmt.Errorf("invalid file header")
	}
	for {
		line, e := r.ReadString('\n')
		if e != nil && e != io.EOF {
			return nil, e
		}
		if line == "" && e == io.EOF {
			break
		}
		row := strings.Fields(line)
		if len(row) < 3 || len(row[0]) != 1 || !validName(row[1]) || db[row[1]] != nil {
			return nil, fmt.Errorf("invalid container record")
		}
		count, err := number(row[2])
		if err != nil || count < 0 || count != len(row)-3 {
			return nil, fmt.Errorf("invalid element count")
		}
		c, err := newContainer(row[0][0])
		if err != nil {
			return nil, err
		}
		if c.kind == 'T' {
			for _, s := range row[3:] {
				value, parseErr := number(s)
				if parseErr != nil {
					return nil, parseErr
				}
				var inserted bool
				c.tree, inserted = insertAVL(c.tree, value)
				if !inserted {
					return nil, fmt.Errorf("duplicate AVL key")
				}
			}
		} else {
			values := make([]string, count)
			for i, s := range row[3:] {
				values[i] = s
			}
			switch c.kind {
			case 'M':
				for _, v := range values {
					c.array.Push(v)
				}
			case 'F', 'L':
				for _, v := range values {
					node := &Link{value: v}
					if c.list.tail == nil {
						c.list.head = node
					} else {
						c.list.tail.next = node
						if c.list.doubly {
							node.prev = c.list.tail
						}
					}
					c.list.tail = node
				}
			case 'S':
				for i := len(values) - 1; i >= 0; i-- {
					c.stack.Push(values[i])
				}
			case 'Q':
				for _, v := range values {
					c.queue.Push(v)
				}
			}
		}
		db[row[1]] = c
		if e == io.EOF {
			break
		}
	}
	return db, nil
}
func (db Database) Save(path string) (err error) {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp.*")
	if err != nil {
		return err
	}
	defer func() { f.Close(); os.Remove(f.Name()) }()
	w := bufio.NewWriter(f)
	if _, err = fmt.Fprintln(w, "LABSTRUCT 1"); err != nil {
		return err
	}
	names := []string{}
	for name := range db {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		c := db[name]
		if c.kind == 'T' {
			values := avlValues(c.tree)
			if _, err = fmt.Fprintf(w, "%c %s %d", c.kind, name, len(values)); err != nil {
				return err
			}
			for _, v := range values {
				if _, err = fmt.Fprintf(w, " %d", v); err != nil {
					return err
				}
			}
		} else {
			values := c.Values(false)
			if _, err = fmt.Fprintf(w, "%c %s %d", c.kind, name, len(values)); err != nil {
				return err
			}
			for _, v := range values {
				if _, err = fmt.Fprintf(w, " %s", v); err != nil {
					return err
				}
			}
		}
		if _, err = fmt.Fprintln(w); err != nil {
			return err
		}
	}
	if err = w.Flush(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func commands() map[string]int {
	m := map[string]int{
		"PRINT": 2, "MPUSH": 3, "MINSERT": 4, "MGET": 3, "MDEL": 3, "MSET": 4, "MLEN": 2,
		"SPUSH": 3, "SPOP": 2, "SGET": 2, "QPUSH": 3, "QPOP": 2, "QGET": 2,
		"TINSERT": 3, "TDEL": 3, "TGET": 3, "TFIND": 3, "ISMEMBER": 3, "TSHOW": 2,
	}
	for _, c := range "MFLSQT" { // Добавлено T для создания
		m[string(c)+"CREATE"] = 2
	}
	for _, c := range "FL" {
		for _, op := range []string{"PUSH", "PUSHFRONT", "PUSHBACK", "DEL", "DELVAL", "GET", "FIND", "DELBEFORE", "DELAFTER"} {
			m[string(c)+op] = 3
		}
		for _, op := range []string{"PUSHBEFORE", "PUSHAFTER"} {
			m[string(c)+op] = 4
		}
		for _, op := range []string{"DELFRONT", "DELBACK", "LEN", "REVERSE"} {
			m[string(c)+op] = 2
		}
	}
	m["LPUSHMANY"] = -1
	m["LPUSHFRONTMANY"] = -1
	return m
}

func (db Database) Execute(query string) (string, bool, error) {
	args := strings.Fields(query)
	if len(args) == 0 {
		return "", false, fmt.Errorf("empty query")
	}
	op := args[0]
	n, ok := commands()[op]
	if !ok {
		return "", false, fmt.Errorf("unknown command")
	}
	if (n < 0 && len(args) < 3) || (n >= 0 && len(args) != n) || !validName(args[1]) {
		return "", false, fmt.Errorf("invalid arguments")
	}

	// Парсим аргументы. Если это число — используем как индекс (a). Если нет — как строку (valA).
	a := 0
	valA := ""
	if n > 2 {
		valA = args[2]
		if v, err := number(args[2]); err == nil {
			a = v
		}
	}
	valB := ""
	if n > 3 {
		valB = args[3]
	}

	c := db[args[1]]
	if op == "PRINT" {
		if c == nil {
			return "", false, fmt.Errorf("container not found")
		}
		if c.kind == 'T' {
			return fmt.Sprint(avlValues(c.tree)), false, nil
		}
		return fmt.Sprint(c.Values(false)), false, nil
	}
	kind := op[0]
	if op == "ISMEMBER" {
		kind = 'T'
	}
	action := op[1:]
	if c != nil && c.kind != kind {
		return "", false, fmt.Errorf("container type mismatch")
	}
	if action == "CREATE" && c != nil {
		return "", false, fmt.Errorf("container already exists")
	}
	if c == nil {
		if action != "CREATE" && action != "PUSH" && action != "PUSHFRONT" && action != "PUSHBACK" &&
			op != "LPUSHMANY" && op != "LPUSHFRONTMANY" && op != "TINSERT" {
			return "", false, fmt.Errorf("container not found; use CREATE or PUSH")
		}
		c, _ = newContainer(kind)
		db[args[1]] = c
	}
	if action == "CREATE" {
		return "OK", true, nil
	}
	switch kind {
	case 'M':
		switch action {
		case "PUSH":
			c.array.Push(valA)
			return valA, true, nil
		case "INSERT":
			return valB, true, c.array.Insert(a, valB)
		case "GET":
			v, e := c.array.Get(a)
			return v, false, e
		case "DEL":
			v, e := c.array.Delete(a)
			return v, true, e
		case "SET":
			return valB, true, c.array.Set(a, valB)
		case "LEN":
			return strconv.Itoa(c.array.size), false, nil
		}
	case 'F', 'L':
		switch action {
		case "PUSHMANY", "PUSHFRONTMANY":
			values := args[2:]
			if action == "PUSHMANY" {
				for _, value := range values {
					c.list.PushBack(value)
				}
			} else {
				for i := len(values) - 1; i >= 0; i-- {
					if err := c.list.Insert(0, values[i]); err != nil {
						return "", false, err
					}
				}
			}
			return fmt.Sprint(values), true, nil
		case "PUSH", "PUSHBACK":
			c.list.PushBack(valA)
			return valA, true, nil
		case "PUSHFRONT":
			return valA, true, c.list.Insert(0, valA)
		case "PUSHBEFORE", "PUSHAFTER":
			index, err := number(valA)
			if err != nil {
				return "", false, fmt.Errorf("list index out of range")
			}
			if _, err := c.list.At(index); err != nil {
				return "", false, err
			}
			if action == "PUSHAFTER" {
				index++
			}
			return valB, true, c.list.Insert(index, valB)
		case "GET":
			p, e := c.list.At(a)
			if e != nil {
				return "", false, e
			}
			return p.value, false, nil
		case "FIND":
			return strconv.Itoa(c.list.Find(valA)), false, nil
		case "LEN":
			return strconv.Itoa(c.list.Len()), false, nil
		case "REVERSE":
			return fmt.Sprint(c.list.Values(true)), false, nil
		case "DELVAL":
			i := c.list.Find(valA)
			if i < 0 {
				return "FALSE", false, nil
			}
			_, e := c.list.Delete(i)
			return "TRUE", true, e
		case "DELFRONT":
			a = 0
		case "DELBACK":
			v, e := c.list.PopBack()
			return v, true, e
		case "DELBEFORE", "DELAFTER":
			index, err := number(valA)
			if err != nil {
				return "", false, fmt.Errorf("list index out of range")
			}
			if _, e := c.list.At(index); e != nil {
				return "", false, e
			}
			if action == "DELAFTER" {
				a = index + 1
			} else {
				a = index - 1
			}
		}
		v, e := c.list.Delete(a)
		return v, true, e
	case 'S':
		if action == "PUSH" {
			c.stack.Push(valA)
			return valA, true, nil
		}
		if action == "POP" {
			v, e := c.stack.Pop()
			return v, true, e
		}
		v, e := c.stack.Peek()
		return v, false, e
	case 'Q':
		if action == "PUSH" {
			c.queue.Push(valA)
			return valA, true, nil
		}
		if action == "POP" {
			v, e := c.queue.Pop()
			return v, true, e
		}
		v, e := c.queue.Peek()
		return v, false, e
	case 'T':
		if op == "TSHOW" {
			return avlDiagram(c.tree), false, nil
		}
		value, err := number(valA)
		if err != nil {
			return "", false, fmt.Errorf("expected a 32-bit integer: %s", valA)
		}
		switch op {
		case "TFIND", "TGET", "ISMEMBER":
			if searchAVL(c.tree, value) {
				return "TRUE", false, nil
			}
			return "FALSE", false, nil
		case "TINSERT":
			var inserted bool
			c.tree, inserted = insertAVL(c.tree, value)
			if inserted {
				return "TRUE", true, nil
			}
			return "FALSE", false, nil
		case "TDEL":
			var removed bool
			c.tree, removed = removeAVL(c.tree, value)
			if removed {
				return "TRUE", true, nil
			}
			return "FALSE", false, nil
		}
	}
	return "", false, fmt.Errorf("unknown command")
}

func avlDiagram(root *AVLNode) string {
	if root == nil {
		return "[]"
	}
	var out strings.Builder
	var draw func(*AVLNode, string, string)
	draw = func(node *AVLNode, indent, label string) {
		if node == nil {
			return
		}
		fmt.Fprintf(&out, "%s%s%d (h=%d, b=%d)\n", indent, label, node.key, node.height, avlBalanceFactor(node))
		draw(node.left, indent+"    ", "L: ")
		draw(node.right, indent+"    ", "R: ")
	}
	draw(root, "", "ROOT: ")
	return strings.TrimSuffix(out.String(), "\n")
}
