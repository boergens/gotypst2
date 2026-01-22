package syntax

// Array is an array: `(1, "hi", 12cm)`.
type AstArray struct{ node *SyntaxNode }

func (a AstArray) ToUntyped() *SyntaxNode { return a.node }
func (a AstArray) AstSpan() Span          { return a.node.Span() }
func (a AstArray) exprMarker()            {}
func (a AstArray) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Array.
func (AstArray) FromUntyped(node *SyntaxNode) (AstArray, bool) {
	if node.Kind() == kindArray {
		return AstArray{node}, true
	}
	return AstArray{}, false
}

// Items returns the array items.
func (a AstArray) Items() []ArrayItem {
	var items []ArrayItem
	for _, child := range a.node.Children() {
		if spread, ok := (AstSpread{}).FromUntyped(child); ok {
			items = append(items, ArrayItemSpread{spread})
		} else if expr, ok := exprFromNode(child); ok {
			items = append(items, ArrayItemPos{expr})
		}
	}
	return items
}

// ArrayItem is an item in an array.
type ArrayItem interface {
	arrayItemMarker()
}

// ArrayItemPos is a positional array item.
type ArrayItemPos struct{ Expr Expr }

func (ArrayItemPos) arrayItemMarker() {}

// ArrayItemSpread is a spread array item.
type ArrayItemSpread struct{ Spread AstSpread }

func (ArrayItemSpread) arrayItemMarker() {}

// Dict is a dictionary: `(thickness: 3pt, dash: "solid")`.
type AstDict struct{ node *SyntaxNode }

func (d AstDict) ToUntyped() *SyntaxNode { return d.node }
func (d AstDict) AstSpan() Span          { return d.node.Span() }
func (d AstDict) exprMarker()            {}
func (d AstDict) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Dict.
func (AstDict) FromUntyped(node *SyntaxNode) (AstDict, bool) {
	if node.Kind() == kindDict {
		return AstDict{node}, true
	}
	return AstDict{}, false
}

// Items returns the dictionary items.
func (d AstDict) Items() []DictItem {
	var items []DictItem
	for _, child := range d.node.Children() {
		if named, ok := (AstNamed{}).FromUntyped(child); ok {
			items = append(items, DictItemNamed{named})
		} else if keyed, ok := (AstKeyed{}).FromUntyped(child); ok {
			items = append(items, DictItemKeyed{keyed})
		} else if spread, ok := (AstSpread{}).FromUntyped(child); ok {
			items = append(items, DictItemSpread{spread})
		}
	}
	return items
}

// DictItem is an item in a dictionary.
type DictItem interface {
	dictItemMarker()
}

// DictItemNamed is a named dictionary item.
type DictItemNamed struct{ Named AstNamed }

func (DictItemNamed) dictItemMarker() {}

// DictItemKeyed is a keyed dictionary item.
type DictItemKeyed struct{ Keyed AstKeyed }

func (DictItemKeyed) dictItemMarker() {}

// DictItemSpread is a spread dictionary item.
type DictItemSpread struct{ Spread AstSpread }

func (DictItemSpread) dictItemMarker() {}

// Named is a named pair: `thickness: 3pt`.
type AstNamed struct{ node *SyntaxNode }

func (n AstNamed) ToUntyped() *SyntaxNode { return n.node }
func (n AstNamed) AstSpan() Span          { return n.node.Span() }

// FromUntyped converts an untyped node to Named.
func (AstNamed) FromUntyped(node *SyntaxNode) (AstNamed, bool) {
	if node.Kind() == kindNamed {
		return AstNamed{node}, true
	}
	return AstNamed{}, false
}

// Name returns the name.
func (n AstNamed) Name() AstIdent {
	return castFirst(n.node, (AstIdent{}).FromUntyped)
}

// Expr returns the value expression.
func (n AstNamed) Expr() Expr {
	return castLastExpr(n.node)
}

// Pattern returns the right-hand side as a pattern.
func (n AstNamed) Pattern() Pattern {
	children := n.node.Children()
	for i := len(children) - 1; i >= 0; i-- {
		return patternFromNode(children[i])
	}
	return PatternNormal{AstNone{placeholder(kindNone)}}
}

// Keyed is a keyed pair: `"spacy key": true`.
type AstKeyed struct{ node *SyntaxNode }

func (k AstKeyed) ToUntyped() *SyntaxNode { return k.node }
func (k AstKeyed) AstSpan() Span          { return k.node.Span() }

// FromUntyped converts an untyped node to Keyed.
func (AstKeyed) FromUntyped(node *SyntaxNode) (AstKeyed, bool) {
	if node.Kind() == kindKeyed {
		return AstKeyed{node}, true
	}
	return AstKeyed{}, false
}

// Key returns the key expression.
func (k AstKeyed) Key() Expr {
	return castFirstExpr(k.node)
}

// Expr returns the value expression.
func (k AstKeyed) Expr() Expr {
	return castLastExpr(k.node)
}

// Spread is spread arguments or an argument sink: `..x`.
type AstSpread struct{ node *SyntaxNode }

func (s AstSpread) ToUntyped() *SyntaxNode { return s.node }
func (s AstSpread) AstSpan() Span          { return s.node.Span() }

// FromUntyped converts an untyped node to Spread.
func (AstSpread) FromUntyped(node *SyntaxNode) (AstSpread, bool) {
	if node.Kind() == kindSpread {
		return AstSpread{node}, true
	}
	return AstSpread{}, false
}

// Expr returns the spread expression.
func (s AstSpread) Expr() Expr {
	return castFirstExpr(s.node)
}

// SinkIdent returns the sink identifier if this is a sink pattern.
func (s AstSpread) SinkIdent() (AstIdent, bool) {
	return tryCastFirst(s.node, (AstIdent{}).FromUntyped)
}

// SinkExpr returns the sink expression for a destructuring assignment.
func (s AstSpread) SinkExpr() (Expr, bool) {
	return tryCastFirstExpr(s.node)
}

// Unary is a unary operation: `-x`.
type AstUnary struct{ node *SyntaxNode }

func (u AstUnary) ToUntyped() *SyntaxNode { return u.node }
func (u AstUnary) AstSpan() Span          { return u.node.Span() }
func (u AstUnary) exprMarker()            {}
func (u AstUnary) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Unary.
func (AstUnary) FromUntyped(node *SyntaxNode) (AstUnary, bool) {
	if node.Kind() == kindUnary {
		return AstUnary{node}, true
	}
	return AstUnary{}, false
}

// Op returns the operator.
func (u AstUnary) Op() UnOp {
	for _, child := range u.node.Children() {
		if op, ok := UnOpWithOK(child.Kind()); ok {
			return op
		}
	}
	return UnOpPos
}

// Expr returns the operand.
func (u AstUnary) Expr() Expr {
	return castFirstExpr(u.node)
}

// UnOpWithOK returns the UnOp for a SyntaxKind with a boolean ok value.
func UnOpWithOK(kind SyntaxKind) (UnOp, bool) {
	switch kind {
	case kindPlus:
		return UnOpPos, true
	case kindMinus:
		return UnOpNeg, true
	case kindNot:
		return UnOpNot, true
	}
	return UnOpPos, false
}

// Binary is a binary operation: `a + b`.
type AstBinary struct{ node *SyntaxNode }

func (b AstBinary) ToUntyped() *SyntaxNode { return b.node }
func (b AstBinary) AstSpan() Span          { return b.node.Span() }
func (b AstBinary) exprMarker()            {}
func (b AstBinary) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Binary.
func (AstBinary) FromUntyped(node *SyntaxNode) (AstBinary, bool) {
	if node.Kind() == kindBinary {
		return AstBinary{node}, true
	}
	return AstBinary{}, false
}

// Op returns the operator.
func (b AstBinary) Op() BinOp {
	for _, child := range b.node.Children() {
		if op, ok := BinOpWithOK(child.Kind()); ok {
			return op
		}
	}
	return BinOpAdd
}

// Lhs returns the left-hand side.
func (b AstBinary) Lhs() Expr {
	return castFirstExpr(b.node)
}

// Rhs returns the right-hand side.
func (b AstBinary) Rhs() Expr {
	return castLastExpr(b.node)
}

// BinOpWithOK returns the BinOp for a SyntaxKind with a boolean ok value.
func BinOpWithOK(kind SyntaxKind) (BinOp, bool) {
	switch kind {
	case kindPlus:
		return BinOpAdd, true
	case kindMinus:
		return BinOpSub, true
	case kindStar:
		return BinOpMul, true
	case kindSlash:
		return BinOpDiv, true
	case EqEq:
		return BinOpEq, true
	case ExclEq:
		return BinOpNeq, true
	case Lt:
		return BinOpLt, true
	case LtEq:
		return BinOpLeq, true
	case Gt:
		return BinOpGt, true
	case GtEq:
		return BinOpGeq, true
	case kindAnd:
		return BinOpAnd, true
	case kindOr:
		return BinOpOr, true
	case kindIn:
		return BinOpIn, true
	case kindNot:
		return BinOpNotIn, true
	case kindEq:
		return BinOpAssign, true
	case PlusEq:
		return BinOpAddAssign, true
	case HyphEq:
		return BinOpSubAssign, true
	case StarEq:
		return BinOpMulAssign, true
	case SlashEq:
		return BinOpDivAssign, true
	}
	return BinOpAdd, false
}

// FieldAccess is a field access: `properties.age`.
type AstFieldAccess struct{ node *SyntaxNode }

func (f AstFieldAccess) ToUntyped() *SyntaxNode { return f.node }
func (f AstFieldAccess) AstSpan() Span          { return f.node.Span() }
func (f AstFieldAccess) exprMarker()            {}
func (f AstFieldAccess) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to FieldAccess.
func (AstFieldAccess) FromUntyped(node *SyntaxNode) (AstFieldAccess, bool) {
	if node.Kind() == kindFieldAccess {
		return AstFieldAccess{node}, true
	}
	return AstFieldAccess{}, false
}

// Target returns the target expression.
func (f AstFieldAccess) Target() Expr {
	return castFirstExpr(f.node)
}

// Field returns the field name.
func (f AstFieldAccess) Field() AstIdent {
	return castLast(f.node, (AstIdent{}).FromUntyped)
}

// FuncCall is an invocation of a function or method: `f(x, y)`.
type AstFuncCall struct{ node *SyntaxNode }

func (c AstFuncCall) ToUntyped() *SyntaxNode { return c.node }
func (c AstFuncCall) AstSpan() Span          { return c.node.Span() }
func (c AstFuncCall) exprMarker()            {}
func (c AstFuncCall) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to FuncCall.
func (AstFuncCall) FromUntyped(node *SyntaxNode) (AstFuncCall, bool) {
	if node.Kind() == kindFuncCall {
		return AstFuncCall{node}, true
	}
	return AstFuncCall{}, false
}

// Callee returns the function being called.
func (c AstFuncCall) Callee() Expr {
	return castFirstExpr(c.node)
}

// Args returns the arguments.
func (c AstFuncCall) Args() AstArgs {
	return castFirst(c.node, (AstArgs{}).FromUntyped)
}

// Args is a function call's argument list: `(12pt, y)`.
type AstArgs struct{ node *SyntaxNode }

func (a AstArgs) ToUntyped() *SyntaxNode { return a.node }
func (a AstArgs) AstSpan() Span          { return a.node.Span() }

// FromUntyped converts an untyped node to Args.
func (AstArgs) FromUntyped(node *SyntaxNode) (AstArgs, bool) {
	if node.Kind() == kindArgs {
		return AstArgs{node}, true
	}
	return AstArgs{}, false
}

// Items returns the argument items.
func (a AstArgs) Items() []Arg {
	var items []Arg
	for _, child := range a.node.Children() {
		if named, ok := (AstNamed{}).FromUntyped(child); ok {
			items = append(items, ArgNamed{named})
		} else if spread, ok := (AstSpread{}).FromUntyped(child); ok {
			items = append(items, ArgSpread{spread})
		} else if expr, ok := exprFromNode(child); ok {
			items = append(items, ArgPos{expr})
		}
	}
	return items
}

// TrailingComma returns whether the arguments have a trailing comma.
func (a AstArgs) TrailingComma() bool {
	children := a.node.Children()
	for i := len(children) - 1; i >= 0; i-- {
		if children[i].Kind() == kindRightParen {
			continue
		}
		return children[i].Kind() == kindComma
	}
	return false
}

// Arg is a function argument.
type Arg interface {
	argMarker()
}

// ArgPos is a positional argument.
type ArgPos struct{ Expr Expr }

func (ArgPos) argMarker() {}

// ArgNamed is a named argument.
type ArgNamed struct{ Named AstNamed }

func (ArgNamed) argMarker() {}

// ArgSpread is a spread argument.
type ArgSpread struct{ Spread AstSpread }

func (ArgSpread) argMarker() {}

// Closure is a closure: `(x, y) => z`.
type AstClosure struct{ node *SyntaxNode }

func (c AstClosure) ToUntyped() *SyntaxNode { return c.node }
func (c AstClosure) AstSpan() Span          { return c.node.Span() }
func (c AstClosure) exprMarker()            {}
func (c AstClosure) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Closure.
func (AstClosure) FromUntyped(node *SyntaxNode) (AstClosure, bool) {
	if node.Kind() == kindClosure {
		return AstClosure{node}, true
	}
	return AstClosure{}, false
}

// Name returns the closure name (for named function syntax).
func (c AstClosure) Name() (AstIdent, bool) {
	return tryCastFirst(c.node, (AstIdent{}).FromUntyped)
}

// Params returns the parameters.
func (c AstClosure) Params() AstParams {
	return castFirst(c.node, (AstParams{}).FromUntyped)
}

// Body returns the body expression.
func (c AstClosure) Body() Expr {
	return castLastExpr(c.node)
}

// Params is a closure's parameters: `(x, y)`.
type AstParams struct{ node *SyntaxNode }

func (p AstParams) ToUntyped() *SyntaxNode { return p.node }
func (p AstParams) AstSpan() Span          { return p.node.Span() }

// FromUntyped converts an untyped node to Params.
func (AstParams) FromUntyped(node *SyntaxNode) (AstParams, bool) {
	if node.Kind() == kindParams {
		return AstParams{node}, true
	}
	return AstParams{}, false
}

// Children returns the parameter items.
func (p AstParams) Children() []Param {
	var params []Param
	for _, child := range p.node.Children() {
		if named, ok := (AstNamed{}).FromUntyped(child); ok {
			params = append(params, ParamNamed{named})
		} else if spread, ok := (AstSpread{}).FromUntyped(child); ok {
			params = append(params, ParamSpread{spread})
		} else {
			pat := patternFromNode(child)
			if _, ok := pat.(patternInvalid); !ok {
				params = append(params, ParamPos{pat})
			}
		}
	}
	return params
}

// Param is a closure parameter.
type Param interface {
	paramMarker()
}

// ParamPos is a positional parameter.
type ParamPos struct{ Pattern Pattern }

func (ParamPos) paramMarker() {}

// ParamNamed is a named parameter with default value.
type ParamNamed struct{ Named AstNamed }

func (ParamNamed) paramMarker() {}

// ParamSpread is a sink parameter.
type ParamSpread struct{ Spread AstSpread }

func (ParamSpread) paramMarker() {}

// UnOp represents a unary operator.
type UnOp int

const (
	// UnOpPos is the plus operator: +
	UnOpPos UnOp = iota
	// UnOpNeg is the negation operator: -
	UnOpNeg
	// UnOpNot is the boolean `not`.
	UnOpNot
)

// FromKind converts a SyntaxKind to a UnOp.
func (UnOp) FromKind(kind SyntaxKind) UnOp {
	switch kind {
	case Plus:
		return UnOpPos
	case Minus:
		return UnOpNeg
	case Not:
		return UnOpNot
	default:
		return UnOpPos
	}
}

// Precedence returns the precedence of this operator.
func (op UnOp) Precedence() uint8 {
	switch op {
	case UnOpPos, UnOpNeg:
		return 7
	case UnOpNot:
		return 4
	default:
		return 0
	}
}

// BinOp represents a binary operator.
type BinOp int

const (
	// BinOpAdd is the addition operator: +
	BinOpAdd BinOp = iota
	// BinOpSub is the subtraction operator: -
	BinOpSub
	// BinOpMul is the multiplication operator: *
	BinOpMul
	// BinOpDiv is the division operator: /
	BinOpDiv
	// BinOpAnd is the short-circuiting boolean `and`.
	BinOpAnd
	// BinOpOr is the short-circuiting boolean `or`.
	BinOpOr
	// BinOpEq is the equality operator: ==
	BinOpEq
	// BinOpNeq is the inequality operator: !=
	BinOpNeq
	// BinOpLt is the less-than operator: <
	BinOpLt
	// BinOpLeq is the less-than or equal operator: <=
	BinOpLeq
	// BinOpGt is the greater-than operator: >
	BinOpGt
	// BinOpGeq is the greater-than or equal operator: >=
	BinOpGeq
	// BinOpAssign is the assignment operator: =
	BinOpAssign
	// BinOpIn is the containment operator: in
	BinOpIn
	// BinOpNotIn is the inverse containment operator: not in
	BinOpNotIn
	// BinOpAddAssign is the add-assign operator: +=
	BinOpAddAssign
	// BinOpSubAssign is the subtract-assign operator: -=
	BinOpSubAssign
	// BinOpMulAssign is the multiply-assign operator: *=
	BinOpMulAssign
	// BinOpDivAssign is the divide-assign operator: /=
	BinOpDivAssign
)

// FromKind converts a SyntaxKind to a BinOp.
func (BinOp) FromKind(kind SyntaxKind) BinOp {
	switch kind {
	case Plus:
		return BinOpAdd
	case Minus:
		return BinOpSub
	case Star:
		return BinOpMul
	case Slash:
		return BinOpDiv
	case And:
		return BinOpAnd
	case Or:
		return BinOpOr
	case EqEq:
		return BinOpEq
	case ExclEq:
		return BinOpNeq
	case Lt:
		return BinOpLt
	case LtEq:
		return BinOpLeq
	case Gt:
		return BinOpGt
	case GtEq:
		return BinOpGeq
	case Eq:
		return BinOpAssign
	case In:
		return BinOpIn
	case PlusEq:
		return BinOpAddAssign
	case HyphEq:
		return BinOpSubAssign
	case StarEq:
		return BinOpMulAssign
	case SlashEq:
		return BinOpDivAssign
	default:
		return BinOpAdd
	}
}

// Precedence returns the precedence of this operator.
func (op BinOp) Precedence() uint8 {
	switch op {
	case BinOpMul, BinOpDiv:
		return 6
	case BinOpAdd, BinOpSub:
		return 5
	case BinOpEq, BinOpNeq, BinOpLt, BinOpLeq, BinOpGt, BinOpGeq, BinOpIn, BinOpNotIn:
		return 4
	case BinOpAnd:
		return 3
	case BinOpOr:
		return 2
	case BinOpAssign, BinOpAddAssign, BinOpSubAssign, BinOpMulAssign, BinOpDivAssign:
		return 1
	default:
		return 0
	}
}

// Assoc returns the associativity of this operator.
func (op BinOp) Assoc() Assoc {
	switch op {
	case BinOpAssign, BinOpAddAssign, BinOpSubAssign, BinOpMulAssign, BinOpDivAssign:
		return AssocRight
	default:
		return AssocLeft
	}
}

// Assoc represents operator associativity.
type Assoc int

const (
	AssocNone Assoc = iota
	AssocLeft
	AssocRight
)
