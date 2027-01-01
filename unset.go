package vascula

// UnsetNames returns, in source order, every name the template assigns or
// captures somewhere but may read before that has run: an assign inside an
// {% if %} that is not taken, inside a loop that may not run, or further down.
// On such a path the read is a render error. Each name is listed once, at its
// first such read.
//
// Every branch counts as possible, also when two conditions always agree, so a
// listed name may never fail in practice. Assigning it a start value at the
// top of the template ({% assign name = nil %}) settles it. Names passed as
// globals have a value already and are not listed.
func (t *Template) UnsetNames(globals ...string) []NameUse {
	w := unsetWalker{lines: lineIndex{src: t.src}, bound: map[string]bool{}, seen: map[string]bool{}}
	collectBoundNames(t.nodes, w.bound)
	for _, name := range append(globals, "settings") {
		delete(w.bound, name)
	}
	w.nodes(t.nodes, nameSet{})
	return w.out
}

// nameSet holds the names that certainly have a value at a point. nil means
// the point is never reached, after a break or continue.
type nameSet map[string]bool

func (s nameSet) with(name string) nameSet {
	if s == nil || s[name] {
		return s
	}
	out := make(nameSet, len(s)+1)
	for k := range s {
		out[k] = true
	}
	out[name] = true
	return out
}

// meet keeps the names set on both ways to a point.
func meet(a, b nameSet) nameSet {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	out := nameSet{}
	for k := range a {
		if b[k] {
			out[k] = true
		}
	}
	return out
}

type unsetWalker struct {
	lines lineIndex
	bound map[string]bool
	seen  map[string]bool
	out   []NameUse
}

// nodes walks a body that starts with the names in set and returns the names
// set at its end.
func (w *unsetWalker) nodes(nodes []node, set nameSet) nameSet {
	for _, n := range nodes {
		if set == nil {
			return nil
		}
		switch v := n.(type) {
		case outputNode:
			w.expr(v.expr, set)
		case assignNode:
			w.expr(v.expr, set)
			set = set.with(v.name)
		case captureNode:
			if set = w.nodes(v.body, set); set != nil {
				set = set.with(v.name)
			}
		case ifNode:
			var end nameSet
			for _, b := range v.branches {
				w.expr(b.cond, set)
				end = meet(end, w.nodes(b.body, set))
			}
			set = meet(end, w.nodes(v.elseBody, set))
		case caseNode:
			w.expr(v.subject, set)
			var end nameSet
			for _, when := range v.whens {
				for _, value := range when.values {
					w.expr(value, set)
				}
				end = meet(end, w.nodes(when.body, set))
			}
			set = meet(end, w.nodes(v.elseBody, set))
		case forNode:
			w.expr(v.coll, set)
			w.expr(v.limit, set)
			w.expr(v.offset, set)
			w.nodes(v.body, set.with(v.varName).with("forloop"))
			w.nodes(v.elseBody, set)
		case renderNode:
			for _, name := range sortedKeys(v.args) {
				w.expr(v.args[name], set)
			}
		case formNode:
			for _, name := range sortedKeys(v.attrs) {
				w.expr(v.attrs[name], set)
			}
			set = w.nodes(v.body, set)
		case hostTagNode:
			w.expr(v.arg, set)
		case cycleNode:
			for _, value := range v.values {
				w.expr(value, set)
			}
		case breakNode, continueNode:
			return nil
		}
	}
	return set
}

func (w *unsetWalker) expr(ex expression, set nameSet) {
	switch x := ex.(type) {
	case varExpr:
		if root := x.segs[0].name; w.bound[root] && !set[root] && !w.seen[root] {
			w.seen[root] = true
			line, col := w.lines.lineCol(x.pos)
			w.out = append(w.out, NameUse{Name: root, Line: line, Col: col})
		}
		for _, seg := range x.segs[1:] {
			if seg.idx != nil {
				w.expr(seg.idx, set)
			}
		}
	case binaryExpr:
		w.expr(x.left, set)
		w.expr(x.right, set)
	case notExpr:
		w.expr(x.inner, set)
	case filterExpr:
		w.expr(x.base, set)
		for _, call := range x.filters {
			for _, arg := range call.args {
				w.expr(arg, set)
			}
			for _, name := range sortedKeys(call.named) {
				w.expr(call.named[name], set)
			}
		}
	case rangeExpr:
		w.expr(x.from, set)
		w.expr(x.to, set)
	}
}
