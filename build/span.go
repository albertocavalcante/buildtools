package build

// Span follows the first and the last child of a node, so finding both ends of
// every node of a long chain takes time in the square of its length. These
// functions find one end.

// firstChild returns the child of x that starts where x does, or nil.
func firstChild(x Expr) Expr {
	switch x := x.(type) {
	case *AssignExpr:
		return x.LHS
	case *BinaryExpr:
		return x.X
	case *CallExpr:
		return x.X
	case *ConditionalExpr:
		return x.Then
	case *DotExpr:
		return x.X
	case *IndexExpr:
		return x.X
	case *KeyValueExpr:
		return x.Key
	case *SliceExpr:
		return x.X
	case *TupleExpr:
		if x.NoBrackets && len(x.List) > 0 {
			return x.List[0]
		}
	case *TypeAppExpr:
		return x.Type
	case *TypedIdent:
		return x.Ident
	}
	return nil
}

// lastChild returns the child of x that ends where x does, or nil.
func lastChild(x Expr) Expr {
	switch x := x.(type) {
	case *AssignExpr:
		return x.RHS
	case *BinaryExpr:
		return x.Y
	case *ConditionalExpr:
		return x.Else
	case *DefStmt:
		return lastStmtOf(x.Body)
	case *ForClause:
		return x.X
	case *ForStmt:
		return lastStmtOf(x.Body)
	case *IfClause:
		return x.Cond
	case *IfStmt:
		if x.False != nil {
			return lastStmtOf(x.False)
		}
		return lastStmtOf(x.True)
	case *KeyValueExpr:
		return x.Value
	case *LambdaExpr:
		return lastStmtOf(x.Body)
	case *ReturnStmt:
		return x.Result
	case *TupleExpr:
		if x.NoBrackets {
			return lastStmtOf(x.List)
		}
	case *TypeAliasStmt:
		return x.Type
	case *TypedIdent:
		return x.Type
	case *UnaryExpr:
		return x.X
	}
	return nil
}

// lastStmtOf returns the last element of list that is not nil, or nil.
func lastStmtOf(list []Expr) Expr {
	for i := len(list) - 1; i >= 0; i-- {
		if list[i] != nil {
			return list[i]
		}
	}
	return nil
}

// startOf returns the start of x.Span().
func startOf(x Expr) Position {
	for child := firstChild(x); child != nil; child = firstChild(x) {
		x = child
	}
	// The Span of these also looks for the end.
	switch x := x.(type) {
	case *DefStmt:
		return x.StartPos
	case *ForClause:
		return x.For
	case *ForStmt:
		return x.For
	case *IfClause:
		return x.If
	case *IfStmt:
		return x.If
	case *LambdaExpr:
		return x.StartPos
	case *ReturnStmt:
		return x.Return
	case *TypeAliasStmt:
		return x.TypePos
	case *UnaryExpr:
		return x.OpStart
	}
	start, _ := x.Span()
	return start
}

// endOf returns the end of x.Span().
func endOf(x Expr) Position {
	for child := lastChild(x); child != nil; child = lastChild(x) {
		x = child
	}
	// The Span of these also walks down for the start.
	switch x := x.(type) {
	case *CallExpr:
		return x.End.Pos.add(")")
	case *DotExpr:
		return x.NamePos.add(x.Name)
	case *IndexExpr:
		return x.End.add("]")
	case *SliceExpr:
		return x.End.add("]")
	case *TypeAppExpr:
		return x.End.Pos.add("]")
	}
	_, end := x.Span()
	return end
}
