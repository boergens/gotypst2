package syntax

// LetBinding is a let binding: `let x = 1`.
type AstLetBinding struct{ node *SyntaxNode }

func (l AstLetBinding) ToUntyped() *SyntaxNode { return l.node }
func (l AstLetBinding) AstSpan() Span          { return l.node.Span() }
func (l AstLetBinding) exprMarker()            {}
func (l AstLetBinding) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to LetBinding.
func (AstLetBinding) FromUntyped(node *SyntaxNode) (AstLetBinding, bool) {
	if node.Kind() == kindLetBinding {
		return AstLetBinding{node}, true
	}
	return AstLetBinding{}, false
}

// Kind returns the kind of let binding.
func (l AstLetBinding) Kind() LetBindingKind {
	// If there's a closure with an identifier, this is a function definition: let f(x) = y
	if closure, ok := tryCastFirst(l.node, (AstClosure{}).FromUntyped); ok {
		if name, ok := closure.Name(); ok {
			return LetBindingClosure{name}
		}
	}
	// Otherwise it's a normal pattern binding
	pat := patternFromNode(l.node)
	return LetBindingNormal{pat}
}

// Init returns the initialization expression, if any.
func (l AstLetBinding) Init() (Expr, bool) {
	// For closures, the init is the closure body
	if _, ok := tryCastFirst(l.node, (AstClosure{}).FromUntyped); ok {
		return nil, false
	}
	return tryCastLastExpr(l.node)
}

// LetBindingKind is the kind of let binding.
type LetBindingKind interface {
	letBindingKindMarker()
	// Bindings returns the identifiers bound by this let.
	Bindings() []AstIdent
}

// LetBindingNormal is a normal pattern binding: `let x = 1`.
type LetBindingNormal struct{ Pattern Pattern }

func (LetBindingNormal) letBindingKindMarker() {}
func (l LetBindingNormal) Bindings() []AstIdent   { return patternBindings(l.Pattern) }

// LetBindingClosure is a function definition: `let f(x) = x + 1`.
type LetBindingClosure struct{ Name AstIdent }

func (LetBindingClosure) letBindingKindMarker() {}
func (l LetBindingClosure) Bindings() []AstIdent   { return []AstIdent{l.Name} }

// DestructAssignment is a destructuring assignment: `(x, y) = (1, 2)`.
type AstDestructAssignment struct{ node *SyntaxNode }

func (d AstDestructAssignment) ToUntyped() *SyntaxNode { return d.node }
func (d AstDestructAssignment) AstSpan() Span          { return d.node.Span() }
func (d AstDestructAssignment) exprMarker()            {}
func (d AstDestructAssignment) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to DestructAssignment.
func (AstDestructAssignment) FromUntyped(node *SyntaxNode) (AstDestructAssignment, bool) {
	if node.Kind() == kindDestructAssignment {
		return AstDestructAssignment{node}, true
	}
	return AstDestructAssignment{}, false
}

// Pattern returns the destructuring pattern.
func (d AstDestructAssignment) Pattern() Pattern {
	return patternFromNode(d.node)
}

// Value returns the value being assigned.
func (d AstDestructAssignment) Value() Expr {
	return castLastExpr(d.node)
}

// SetRule is a set rule: `set text(...)`.
type AstSetRule struct{ node *SyntaxNode }

func (s AstSetRule) ToUntyped() *SyntaxNode { return s.node }
func (s AstSetRule) AstSpan() Span          { return s.node.Span() }
func (s AstSetRule) exprMarker()            {}
func (s AstSetRule) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to SetRule.
func (AstSetRule) FromUntyped(node *SyntaxNode) (AstSetRule, bool) {
	if node.Kind() == kindSetRule {
		return AstSetRule{node}, true
	}
	return AstSetRule{}, false
}

// Target returns the function to set properties on.
func (s AstSetRule) Target() Expr {
	return castFirstExpr(s.node)
}

// Args returns the style properties.
func (s AstSetRule) Args() AstArgs {
	return castFirst(s.node, (AstArgs{}).FromUntyped)
}

// Condition returns the optional condition.
func (s AstSetRule) Condition() (Expr, bool) {
	// The condition comes after the `if` keyword
	foundIf := false
	for _, child := range s.node.Children() {
		if child.Kind() == kindIf {
			foundIf = true
			continue
		}
		if foundIf {
			return exprFromNode(child)
		}
	}
	return nil, false
}

// ShowRule is a show rule: `show heading: it => emph(it.body)`.
type AstShowRule struct{ node *SyntaxNode }

func (s AstShowRule) ToUntyped() *SyntaxNode { return s.node }
func (s AstShowRule) AstSpan() Span          { return s.node.Span() }
func (s AstShowRule) exprMarker()            {}
func (s AstShowRule) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to ShowRule.
func (AstShowRule) FromUntyped(node *SyntaxNode) (AstShowRule, bool) {
	if node.Kind() == kindShowRule {
		return AstShowRule{node}, true
	}
	return AstShowRule{}, false
}

// Selector returns the selector (what nodes to apply the rule to).
func (s AstShowRule) Selector() (Expr, bool) {
	// Selector is before the colon, if there is one
	for _, child := range s.node.Children() {
		if child.Kind() == kindColon {
			return nil, false
		}
		if expr, ok := exprFromNode(child); ok {
			return expr, true
		}
	}
	return nil, false
}

// Transform returns the transformation recipe.
func (s AstShowRule) Transform() Expr {
	return castLastExpr(s.node)
}

// Contextual is a contextual expression: `context text.lang`.
type AstContextual struct{ node *SyntaxNode }

func (c AstContextual) ToUntyped() *SyntaxNode { return c.node }
func (c AstContextual) AstSpan() Span          { return c.node.Span() }
func (c AstContextual) exprMarker()            {}
func (c AstContextual) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Contextual.
func (AstContextual) FromUntyped(node *SyntaxNode) (AstContextual, bool) {
	if node.Kind() == kindContextual {
		return AstContextual{node}, true
	}
	return AstContextual{}, false
}

// Body returns the body expression.
func (c AstContextual) Body() Expr {
	return castFirstExpr(c.node)
}

// Conditional is an if-else conditional: `if x { y } else { z }`.
type AstConditional struct{ node *SyntaxNode }

func (c AstConditional) ToUntyped() *SyntaxNode { return c.node }
func (c AstConditional) AstSpan() Span          { return c.node.Span() }
func (c AstConditional) exprMarker()            {}
func (c AstConditional) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to Conditional.
func (AstConditional) FromUntyped(node *SyntaxNode) (AstConditional, bool) {
	if node.Kind() == kindConditional {
		return AstConditional{node}, true
	}
	return AstConditional{}, false
}

// Condition returns the condition.
func (c AstConditional) Condition() Expr {
	return castFirstExpr(c.node)
}

// IfBody returns the if branch body.
func (c AstConditional) IfBody() Expr {
	expr, _ := nthExpr(c.node, 1)
	if expr == nil {
		return AstNone{placeholder(kindNone)}
	}
	return expr
}

// ElseBody returns the else branch body, if any.
func (c AstConditional) ElseBody() (Expr, bool) {
	return nthExpr(c.node, 2)
}

// WhileLoop is a while loop: `while x { y }`.
type AstWhileLoop struct{ node *SyntaxNode }

func (w AstWhileLoop) ToUntyped() *SyntaxNode { return w.node }
func (w AstWhileLoop) AstSpan() Span          { return w.node.Span() }
func (w AstWhileLoop) exprMarker()            {}
func (w AstWhileLoop) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to WhileLoop.
func (AstWhileLoop) FromUntyped(node *SyntaxNode) (AstWhileLoop, bool) {
	if node.Kind() == kindWhileLoop {
		return AstWhileLoop{node}, true
	}
	return AstWhileLoop{}, false
}

// Condition returns the condition.
func (w AstWhileLoop) Condition() Expr {
	return castFirstExpr(w.node)
}

// Body returns the loop body.
func (w AstWhileLoop) Body() Expr {
	return castLastExpr(w.node)
}

// ForLoop is a for loop: `for x in y { z }`.
type AstForLoop struct{ node *SyntaxNode }

func (f AstForLoop) ToUntyped() *SyntaxNode { return f.node }
func (f AstForLoop) AstSpan() Span          { return f.node.Span() }
func (f AstForLoop) exprMarker()            {}
func (f AstForLoop) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to ForLoop.
func (AstForLoop) FromUntyped(node *SyntaxNode) (AstForLoop, bool) {
	if node.Kind() == kindForLoop {
		return AstForLoop{node}, true
	}
	return AstForLoop{}, false
}

// Pattern returns the binding pattern.
func (f AstForLoop) Pattern() Pattern {
	return patternFromNode(f.node)
}

// Iterable returns the iterable expression.
func (f AstForLoop) Iterable() Expr {
	// The iterable is after the `in` keyword
	foundIn := false
	for _, child := range f.node.Children() {
		if child.Kind() == kindIn {
			foundIn = true
			continue
		}
		if foundIn {
			if expr, ok := exprFromNode(child); ok {
				return expr
			}
		}
	}
	return AstNone{placeholder(kindNone)}
}

// Body returns the loop body.
func (f AstForLoop) Body() Expr {
	return castLastExpr(f.node)
}

// LoopBreak is a break from a loop: `break`.
type AstLoopBreak struct{ node *SyntaxNode }

func (l AstLoopBreak) ToUntyped() *SyntaxNode { return l.node }
func (l AstLoopBreak) AstSpan() Span          { return l.node.Span() }
func (l AstLoopBreak) exprMarker()            {}
func (l AstLoopBreak) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to LoopBreak.
func (AstLoopBreak) FromUntyped(node *SyntaxNode) (AstLoopBreak, bool) {
	if node.Kind() == kindLoopBreak {
		return AstLoopBreak{node}, true
	}
	return AstLoopBreak{}, false
}

// LoopContinue is a continue in a loop: `continue`.
type AstLoopContinue struct{ node *SyntaxNode }

func (l AstLoopContinue) ToUntyped() *SyntaxNode { return l.node }
func (l AstLoopContinue) AstSpan() Span          { return l.node.Span() }
func (l AstLoopContinue) exprMarker()            {}
func (l AstLoopContinue) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to LoopContinue.
func (AstLoopContinue) FromUntyped(node *SyntaxNode) (AstLoopContinue, bool) {
	if node.Kind() == kindLoopContinue {
		return AstLoopContinue{node}, true
	}
	return AstLoopContinue{}, false
}

// FuncReturn is a return from a function: `return`, `return x + 1`.
type AstFuncReturn struct{ node *SyntaxNode }

func (r AstFuncReturn) ToUntyped() *SyntaxNode { return r.node }
func (r AstFuncReturn) AstSpan() Span          { return r.node.Span() }
func (r AstFuncReturn) exprMarker()            {}
func (r AstFuncReturn) IsLiteral() bool        { return false }

// FromUntyped converts an untyped node to FuncReturn.
func (AstFuncReturn) FromUntyped(node *SyntaxNode) (AstFuncReturn, bool) {
	if node.Kind() == kindFuncReturn {
		return AstFuncReturn{node}, true
	}
	return AstFuncReturn{}, false
}

// Body returns the return value, if any.
func (r AstFuncReturn) Body() (Expr, bool) {
	return tryCastFirstExpr(r.node)
}
