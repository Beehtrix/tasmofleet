package web

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// Why: the audit log is the one page where a person reads what happened, and the user page's Recent activity
// reads the same phrases (#1118). An action key that has no phrase shows up as its own name ("Device fwreach"),
// an internal name the person cannot act on. A new record call site must therefore bring its phrase, and this
// test finds the call sites by reading the source: the keys are string literals at the places that record
// them, so it collects them with go/ast instead of keeping a second list that drifts.

// auditKeyScan resolves what a model.AuditEvent's Action can hold at every record site under internal/ and cmd/
// (the admin command records user and session actions too).
type auditKeyScan struct {
	fset  *token.FileSet
	pkgs  map[string]*scanPkg // by directory
	fails []string
	seen  map[string]bool // resolution in progress, so a cycle ends
}

type scanPkg struct {
	dir   string
	files []*ast.File
	funcs map[string][]*ast.FuncDecl
	decls map[string]ast.Expr // package-level const and var values by name
}

func loadAuditKeyScan(t *testing.T) *auditKeyScan {
	t.Helper()
	_, self, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the source tree")
	}
	s := &auditKeyScan{fset: token.NewFileSet(), pkgs: map[string]*scanPkg{}, seen: map[string]bool{}}
	for _, sub := range []string{"internal", "cmd"} {
		s.load(t, filepath.Join(filepath.Dir(self), "..", "..", sub))
	}
	return s
}

func (s *auditKeyScan) load(t *testing.T, root string) {
	t.Helper()
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		n := d.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") || strings.HasSuffix(n, "_templ.go") {
			return nil
		}
		f, perr := parser.ParseFile(s.fset, path, nil, parser.SkipObjectResolution)
		if perr != nil {
			return perr
		}
		dir := filepath.Dir(path)
		p := s.pkgs[dir]
		if p == nil {
			p = &scanPkg{dir: dir, funcs: map[string][]*ast.FuncDecl{}, decls: map[string]ast.Expr{}}
			s.pkgs[dir] = p
		}
		p.files = append(p.files, f)
		for _, decl := range f.Decls {
			switch dd := decl.(type) {
			case *ast.FuncDecl:
				p.funcs[dd.Name.Name] = append(p.funcs[dd.Name.Name], dd)
			case *ast.GenDecl:
				for _, sp := range dd.Specs {
					if vs, ok := sp.(*ast.ValueSpec); ok {
						for i, nm := range vs.Names {
							if i < len(vs.Values) {
								p.decls[nm.Name] = vs.Values[i]
							}
						}
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// recordedKeys is every action key recorded under internal/ and cmd/, with a place that records it.
func (s *auditKeyScan) recordedKeys() map[string]string {
	keys := map[string]string{}
	for _, p := range s.pkgs {
		for _, f := range p.files {
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil {
					continue
				}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					cl, ok := n.(*ast.CompositeLit)
					if !ok || !isAuditEventType(cl.Type) {
						return true
					}
					at := s.fset.Position(cl.Pos()).String()
					var action ast.Expr
					for _, el := range cl.Elts {
						if kv, ok := el.(*ast.KeyValueExpr); ok {
							if id, ok := kv.Key.(*ast.Ident); ok && id.Name == "Action" {
								action = kv.Value
							}
						}
					}
					if action == nil {
						s.fails = append(s.fails, at+": AuditEvent without an Action")
						return true
					}
					vals, ok := s.resolve(action, p, closureAsFunc(fn, cl, action))
					if !ok {
						s.fails = append(s.fails, at+": cannot resolve Action "+exprText(action))
						return true
					}
					for _, v := range vals {
						if v != "" {
							keys[v] = at
						}
					}
					return true
				})
			}
		}
	}
	return keys
}

// closureAsFunc handles a record helper kept in a variable ("record = func(action, ...) { ...AuditEvent{Action:
// action} }"): when the Action is a parameter of the function literal that holds the event, the literal is treated
// as a function named after the variable, so its parameter resolves through the calls of that variable. In every
// other case it returns fn unchanged.
func closureAsFunc(fn *ast.FuncDecl, cl *ast.CompositeLit, action ast.Expr) *ast.FuncDecl {
	id, ok := action.(*ast.Ident)
	if !ok {
		return fn
	}
	out := fn
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || len(as.Lhs) != len(as.Rhs) {
			return true
		}
		for i, rhs := range as.Rhs {
			lit, isLit := rhs.(*ast.FuncLit)
			name, isName := as.Lhs[i].(*ast.Ident)
			if !isLit || !isName || cl.Pos() < lit.Pos() || cl.End() > lit.End() {
				continue
			}
			for _, f := range lit.Type.Params.List {
				for _, nm := range f.Names {
					if nm.Name == id.Name {
						out = &ast.FuncDecl{Name: name, Type: lit.Type, Body: lit.Body}
					}
				}
			}
		}
		return true
	})
	return out
}

func isAuditEventType(e ast.Expr) bool {
	sel, ok := e.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "AuditEvent"
}

func exprText(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.Ident:
		return v.Name
	case *ast.SelectorExpr:
		return exprText(v.X) + "." + v.Sel.Name
	case *ast.CallExpr:
		return exprText(v.Fun) + "(...)"
	case *ast.BinaryExpr:
		return exprText(v.X) + " " + v.Op.String() + " " + exprText(v.Y)
	case *ast.BasicLit:
		return v.Value
	}
	return "expression"
}

// resolve returns every string the expression can hold at fn in p; false when one path cannot be followed, so a new
// way of passing an action key fails the test instead of slipping past it.
func (s *auditKeyScan) resolve(e ast.Expr, p *scanPkg, fn *ast.FuncDecl) ([]string, bool) {
	switch v := e.(type) {
	case *ast.ParenExpr:
		return s.resolve(v.X, p, fn)
	case *ast.BasicLit:
		if v.Kind != token.STRING {
			return nil, false
		}
		u, err := strconv.Unquote(v.Value)
		return []string{u}, err == nil
	case *ast.BinaryExpr:
		if v.Op != token.ADD {
			return nil, false
		}
		left, ok := s.resolve(v.X, p, fn)
		if !ok {
			return nil, false
		}
		// "prefix." + x where x is the tag of a switch of this function: the prefix and each case.
		if id, ok := v.Y.(*ast.Ident); ok {
			if cases, found := switchCases(fn, id.Name); found {
				var out []string
				for _, l := range left {
					for _, c := range cases {
						out = append(out, l+c)
					}
				}
				return out, true
			}
		}
		right, ok := s.resolve(v.Y, p, fn)
		if !ok {
			return nil, false
		}
		var out []string
		for _, l := range left {
			for _, r := range right {
				out = append(out, l+r)
			}
		}
		return out, true
	case *ast.Ident:
		return s.resolveIdent(v.Name, p, fn)
	case *ast.CallExpr:
		return s.resolveCall(v, p, 0)
	case *ast.SelectorExpr:
		return s.resolveField(v.Sel.Name, p)
	}
	return nil, false
}

func (s *auditKeyScan) once(key string) bool {
	if s.seen[key] {
		return false
	}
	s.seen[key] = true
	return true
}

func (s *auditKeyScan) resolveIdent(name string, p *scanPkg, fn *ast.FuncDecl) ([]string, bool) {
	key := p.dir + "|" + strconv.Itoa(int(fn.Pos())) + "|" + name
	if !s.once(key) {
		return nil, true // a cycle adds nothing new
	}
	defer delete(s.seen, key)
	// A parameter: whatever its callers pass.
	i := 0
	for _, f := range fn.Type.Params.List {
		for _, nm := range f.Names {
			if nm.Name == name {
				return s.fromCallers(fn, p, i)
			}
			i++
		}
	}
	// A local: whatever is assigned to it.
	var out []string
	found, ok := false, true
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch st := n.(type) {
		case *ast.AssignStmt:
			for i, lhs := range st.Lhs {
				if id, isId := lhs.(*ast.Ident); isId && id.Name == name {
					found = true
					vals, vok := s.resolveRHS(st.Rhs, i, len(st.Lhs), p, fn)
					out, ok = append(out, vals...), ok && vok
				}
			}
		case *ast.ValueSpec:
			for i, nm := range st.Names {
				if nm.Name == name && i < len(st.Values) {
					found = true
					vals, vok := s.resolveRHS(st.Values, i, len(st.Names), p, fn)
					out, ok = append(out, vals...), ok && vok
				}
			}
		}
		return true
	})
	if found {
		return out, ok
	}
	// A package-level constant or variable.
	if v, isDecl := p.decls[name]; isDecl {
		return s.resolve(v, p, fn)
	}
	return nil, false
}

// resolveRHS is the value assigned at position i of a (possibly multi-value) assignment.
func (s *auditKeyScan) resolveRHS(rhs []ast.Expr, i, n int, p *scanPkg, fn *ast.FuncDecl) ([]string, bool) {
	if len(rhs) == n {
		return s.resolve(rhs[i], p, fn)
	}
	if len(rhs) == 1 {
		if call, ok := rhs[0].(*ast.CallExpr); ok {
			return s.resolveCall(call, p, i)
		}
	}
	return nil, false
}

// fromCallers resolves argument idx of every call of fn in its package.
func (s *auditKeyScan) fromCallers(fn *ast.FuncDecl, p *scanPkg, idx int) ([]string, bool) {
	nparams := 0
	for _, f := range fn.Type.Params.List {
		nparams += len(f.Names)
	}
	var out []string
	calls, ok := 0, true
	for _, f := range p.files {
		for _, decl := range f.Decls {
			caller, isFn := decl.(*ast.FuncDecl)
			if !isFn || caller.Body == nil {
				continue
			}
			ast.Inspect(caller.Body, func(n ast.Node) bool {
				call, isCall := n.(*ast.CallExpr)
				if !isCall || calleeName(call) != fn.Name.Name || len(call.Args) != nparams {
					return true
				}
				calls++
				vals, vok := s.resolve(call.Args[idx], p, caller)
				out, ok = append(out, vals...), ok && vok
				return true
			})
		}
	}
	return out, ok && calls > 0
}

func calleeName(c *ast.CallExpr) string {
	switch f := c.Fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		return f.Sel.Name
	}
	return ""
}

// resolveCall is what result idx of a call returns: the return statements of the function or method it names.
func (s *auditKeyScan) resolveCall(c *ast.CallExpr, p *scanPkg, idx int) ([]string, bool) {
	var out []string
	found := false
	for _, callee := range p.funcs[calleeName(c)] {
		if callee.Body == nil {
			continue
		}
		found = true
		ast.Inspect(callee.Body, func(n ast.Node) bool {
			if _, lit := n.(*ast.FuncLit); lit {
				return false
			}
			if ret, ok := n.(*ast.ReturnStmt); ok && idx < len(ret.Results) {
				vals, vok := s.resolve(ret.Results[idx], p, callee)
				if !vok {
					s.fails = append(s.fails, s.fset.Position(ret.Pos()).String()+": cannot resolve returned "+exprText(ret.Results[idx]))
				}
				out = append(out, vals...)
			}
			return true
		})
	}
	return out, found
}

// resolveField is every value a struct field of that name is given in the package, by composite literal or assignment.
func (s *auditKeyScan) resolveField(field string, p *scanPkg) ([]string, bool) {
	var out []string
	found, ok := false, true
	for _, f := range p.files {
		for _, decl := range f.Decls {
			fn, isFn := decl.(*ast.FuncDecl)
			if !isFn || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch st := n.(type) {
				case *ast.KeyValueExpr:
					if id, isId := st.Key.(*ast.Ident); isId && id.Name == field {
						found = true
						vals, vok := s.resolve(st.Value, p, fn)
						out, ok = append(out, vals...), ok && vok
					}
				case *ast.AssignStmt:
					for i, lhs := range st.Lhs {
						if sel, isSel := lhs.(*ast.SelectorExpr); isSel && sel.Sel.Name == field && len(st.Rhs) == len(st.Lhs) {
							found = true
							vals, vok := s.resolve(st.Rhs[i], p, fn)
							out, ok = append(out, vals...), ok && vok
						}
					}
				}
				return true
			})
		}
	}
	return out, ok && found
}

// switchCases are the string cases of every "switch name" in fn.
func switchCases(fn *ast.FuncDecl, name string) ([]string, bool) {
	var out []string
	found := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		sw, ok := n.(*ast.SwitchStmt)
		if !ok {
			return true
		}
		if id, isId := sw.Tag.(*ast.Ident); !isId || id.Name != name {
			return true
		}
		found = true
		for _, c := range sw.Body.List {
			for _, ex := range c.(*ast.CaseClause).List {
				if lit, isLit := ex.(*ast.BasicLit); isLit && lit.Kind == token.STRING {
					if u, err := strconv.Unquote(lit.Value); err == nil {
						out = append(out, u)
					}
				}
			}
		}
		return true
	})
	return out, found
}

// Why: see the file comment. Fails twice over: for a record site whose key the scan cannot follow (so a new way
// of passing a key cannot hide), and for every recorded key that has no entry in auditLabels.
func TestEveryRecordedAuditActionHasAPhrase(t *testing.T) {
	s := loadAuditKeyScan(t)
	keys := s.recordedKeys()
	if len(keys) < 60 {
		t.Fatalf("the scan found only %d action keys; it no longer reads the record sites", len(keys))
	}
	for _, f := range s.fails {
		t.Errorf("record site not followed: %s", f)
	}
	var missing []string
	for k := range keys {
		if _, ok := auditLabels[k]; !ok {
			missing = append(missing, k)
		}
	}
	sort.Strings(missing)
	for _, k := range missing {
		t.Errorf("action %q (recorded at %s) has no phrase in auditLabels", k, keys[k])
	}
}
