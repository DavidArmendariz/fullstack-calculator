package calculator

import (
	"fmt"
	"math/big"
)

type Op byte

const (
	OpAdd     Op = '+'
	OpSub     Op = '-'
	OpMul     Op = '*'
	OpDiv     Op = '/'
	OpPercent Op = '%'
	OpPow     Op = '^'
)

type Node interface {
	Pos() int
	String() string
}

type Number struct {
	Value    *big.Rat
	Text     string
	Position int
}

type Negate struct {
	Operand  Node
	Position int
}

type Binary struct {
	Op       Op
	Left     Node
	Right    Node
	Position int
}

type Sqrt struct {
	Arg      Node
	Position int
}

func (n *Number) Pos() int { return n.Position }
func (n *Negate) Pos() int { return n.Position }
func (n *Binary) Pos() int { return n.Position }
func (n *Sqrt) Pos() int   { return n.Position }

func (n *Number) String() string { return n.Text }
func (n *Negate) String() string { return fmt.Sprintf("(-%s)", n.Operand) }
func (n *Binary) String() string { return fmt.Sprintf("(%s %c %s)", n.Left, n.Op, n.Right) }
func (n *Sqrt) String() string   { return fmt.Sprintf("sqrt(%s)", n.Arg) }
