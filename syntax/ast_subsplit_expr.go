package syntax

// Expr is an expression in markup, math or code.
// This is a sum type implemented as an interface.
type Expr interface {
	AstNode
	exprMarker()
	// IsLiteral returns whether the expression is a literal.
	IsLiteral() bool
}

// exprFromNode converts a SyntaxNode to an Expr (skipping Space).
func exprFromNode(node *SyntaxNode) (Expr, bool) {
	switch node.Kind() {
	case kindSpace:
		return nil, false // Skipped unless using exprFromNodeWithSpace
	case kindLinebreak:
		return AstLinebreak{node}, true
	case kindParbreak:
		return AstParbreak{node}, true
	case kindText:
		return AstText{node}, true
	case kindEscape:
		return AstEscape{node}, true
	case kindShorthand:
		return AstShorthand{node}, true
	case kindSmartQuote:
		return AstSmartQuote{node}, true
	case kindStrong:
		return AstStrong{node}, true
	case kindEmph:
		return AstEmph{node}, true
	case kindRaw:
		return AstRaw{node}, true
	case kindLink:
		return AstLink{node}, true
	case kindLabel:
		return AstLabel{node}, true
	case kindRef:
		return AstRef{node}, true
	case kindHeading:
		return AstHeading{node}, true
	case kindListItem:
		return AstListItem{node}, true
	case kindEnumItem:
		return AstEnumItem{node}, true
	case kindTermItem:
		return AstTermItem{node}, true
	case kindEquation:
		return AstEquation{node}, true
	case kindMath:
		return AstMath{node}, true
	case kindMathText:
		return AstMathText{node}, true
	case kindMathIdent:
		return AstMathIdent{node}, true
	case kindMathShorthand:
		return AstMathShorthand{node}, true
	case kindMathAlignPoint:
		return AstMathAlignPoint{node}, true
	case kindMathDelimited:
		return AstMathDelimited{node}, true
	case kindMathAttach:
		return AstMathAttach{node}, true
	case kindMathPrimes:
		return AstMathPrimes{node}, true
	case kindMathFrac:
		return AstMathFrac{node}, true
	case kindMathRoot:
		return AstMathRoot{node}, true
	case kindIdent:
		return AstIdent{node}, true
	case kindNone:
		return AstNone{node}, true
	case kindAuto:
		return AstAuto{node}, true
	case kindBool:
		return AstBool{node}, true
	case kindInt:
		return AstInt{node}, true
	case kindFloat:
		return AstFloat{node}, true
	case kindNumeric:
		return AstNumeric{node}, true
	case kindStr:
		return AstStr{node}, true
	case kindCodeBlock:
		return AstCodeBlock{node}, true
	case kindContentBlock:
		return AstContentBlock{node}, true
	case kindParenthesized:
		return AstParenthesized{node}, true
	case kindArray:
		return AstArray{node}, true
	case kindDict:
		return AstDict{node}, true
	case kindUnary:
		return AstUnary{node}, true
	case kindBinary:
		return AstBinary{node}, true
	case kindFieldAccess:
		return AstFieldAccess{node}, true
	case kindFuncCall:
		return AstFuncCall{node}, true
	case kindClosure:
		return AstClosure{node}, true
	case kindLetBinding:
		return AstLetBinding{node}, true
	case kindDestructAssignment:
		return AstDestructAssignment{node}, true
	case kindSetRule:
		return AstSetRule{node}, true
	case kindShowRule:
		return AstShowRule{node}, true
	case kindContextual:
		return AstContextual{node}, true
	case kindConditional:
		return AstConditional{node}, true
	case kindWhileLoop:
		return AstWhileLoop{node}, true
	case kindForLoop:
		return AstForLoop{node}, true
	case kindModuleImport:
		return AstModuleImport{node}, true
	case kindModuleInclude:
		return AstModuleInclude{node}, true
	case kindLoopBreak:
		return AstLoopBreak{node}, true
	case kindLoopContinue:
		return AstLoopContinue{node}, true
	case kindFuncReturn:
		return AstFuncReturn{node}, true
	default:
		return nil, false
	}
}

// exprFromNodeWithSpace converts a SyntaxNode to an Expr, including Space nodes.
func exprFromNodeWithSpace(node *SyntaxNode) (Expr, bool) {
	if node.Kind() == kindSpace {
		return AstSpace{node}, true
	}
	return exprFromNode(node)
}

// ExprHash returns whether the expression can be embedded into markup with a hash.
func ExprHash(e Expr) bool {
	switch e.(type) {
	case AstIdent, AstNone, AstAuto, AstBool, AstInt, AstFloat, AstNumeric, AstStr,
		AstCodeBlock, AstContentBlock, AstArray, AstDict, AstParenthesized,
		AstFieldAccess, AstFuncCall, AstLetBinding, AstSetRule, AstShowRule,
		AstContextual, AstConditional, AstWhileLoop, AstForLoop,
		AstModuleImport, AstModuleInclude, AstLoopBreak, AstLoopContinue, AstFuncReturn:
		return true
	}
	return false
}


// castFirst finds the first child that can be cast to the target type.
func castFirst[T AstNode](node *SyntaxNode, fromUntyped func(*SyntaxNode) (T, bool)) T {
	for _, child := range node.Children() {
		if result, ok := fromUntyped(child); ok {
			return result
		}
	}
	var zero T
	return zero
}

// castLast finds the last child that can be cast to the target type.
func castLast[T AstNode](node *SyntaxNode, fromUntyped func(*SyntaxNode) (T, bool)) T {
	children := node.Children()
	for i := len(children) - 1; i >= 0; i-- {
		if result, ok := fromUntyped(children[i]); ok {
			return result
		}
	}
	var zero T
	return zero
}

// tryCastFirst tries to find the first child that can be cast to the target type.
func tryCastFirst[T AstNode](node *SyntaxNode, fromUntyped func(*SyntaxNode) (T, bool)) (T, bool) {
	for _, child := range node.Children() {
		if result, ok := fromUntyped(child); ok {
			return result, true
		}
	}
	var zero T
	return zero, false
}

// tryCastLast tries to find the last child that can be cast to the target type.
func tryCastLast[T AstNode](node *SyntaxNode, fromUntyped func(*SyntaxNode) (T, bool)) (T, bool) {
	children := node.Children()
	for i := len(children) - 1; i >= 0; i-- {
		if result, ok := fromUntyped(children[i]); ok {
			return result, true
		}
	}
	var zero T
	return zero, false
}

// castFirstExpr finds the first child that can be cast to Expr.
func castFirstExpr(node *SyntaxNode) Expr {
	for _, child := range node.Children() {
		if expr, ok := exprFromNode(child); ok {
			return expr
		}
	}
	return AstNone{placeholder(kindNone)}
}

// castLastExpr finds the last child that can be cast to Expr.
func castLastExpr(node *SyntaxNode) Expr {
	children := node.Children()
	for i := len(children) - 1; i >= 0; i-- {
		if expr, ok := exprFromNode(children[i]); ok {
			return expr
		}
	}
	return AstNone{placeholder(kindNone)}
}

// tryCastFirstExpr tries to find the first child that can be cast to Expr.
func tryCastFirstExpr(node *SyntaxNode) (Expr, bool) {
	for _, child := range node.Children() {
		if expr, ok := exprFromNode(child); ok {
			return expr, true
		}
	}
	return nil, false
}

// tryCastLastExpr tries to find the last child that can be cast to Expr.
func tryCastLastExpr(node *SyntaxNode) (Expr, bool) {
	children := node.Children()
	for i := len(children) - 1; i >= 0; i-- {
		if expr, ok := exprFromNode(children[i]); ok {
			return expr, true
		}
	}
	return nil, false
}

// nthExpr finds the nth child that can be cast to Expr (0-indexed).
func nthExpr(node *SyntaxNode, n int) (Expr, bool) {
	count := 0
	for _, child := range node.Children() {
		if expr, ok := exprFromNode(child); ok {
			if count == n {
				return expr, true
			}
			count++
		}
	}
	return nil, false
}
