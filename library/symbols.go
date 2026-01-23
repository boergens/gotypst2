package library

// symbolsDefine hooks up all symbol definitions.
func symbolsDefine(global *Scope) {
	global.StartCategory(CategorySymbols)
	extendScopeFromCodexModule(global, CodexROOT)
	global.ResetCategory()
}

// symbolsDefineMath hooks up all math symbol definitions, i.e., elements of the sym module.
func symbolsDefineMath(math *Scope) {
	extendScopeFromCodexModule(math, CodexSYM)
}

func extendScopeFromCodexModule(scope *Scope, module CodexModule) {
	for _, entry := range module.Iter() {
		var value Value
		switch d := entry.Def.(type) {
		case CodexDefSymbol:
			value = ValueSymbol{V: symbolFromCodex(d.V)}
		case CodexDefModule:
			value = ValueModule{V: NewModule(entry.Name, scopeFromCodexModule(d.V))}
		}
		scopeBinding := scope.Define(entry.Name, value)
		if entry.Deprecation != nil {
			scopeBinding.Deprecated(NewDeprecation().WithMessage(*entry.Deprecation))
		}
	}
}

func scopeFromCodexModule(module CodexModule) Scope {
	scope := NewScope()
	extendScopeFromCodexModule(&scope, module)
	return scope
}

func symbolFromCodex(symbol CodexSymbol) Symbol {
	switch s := symbol.(type) {
	case CodexSymbolSingle:
		return SymbolSingle(s.V)
	case CodexSymbolMulti:
		return SymbolList(s.V)
	default:
		return Symbol{}
	}
}
