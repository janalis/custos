// Package repeatedrectanglesum implements the native RepeatedRectangleSum inspection.
package repeatedrectanglesum

import (
	"fmt"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/astquery"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

const message = "Index rectangle sums once: repeated cell scans can become O(r*c+q) time with O(r*c) auxiliary space."

type rule struct{}

// New constructs the repeated rectangle-sum inspection.
func New() analysis.Rule { return rule{} }
func (rule) ID() string  { return "RepeatedRectangleSum" }
func (rule) Kinds() []syntax.NodeKind {
	return []syntax.NodeKind{syntax.KFunction, syntax.KMethod, syntax.KClosure}
}

func variable(e syntax.Expr) string {
	if v, ok := e.(*syntax.Variable); ok {
		return v.Name
	}
	return ""
}

func assign(s syntax.Stmt) *syntax.Assign {
	st, ok := s.(*syntax.ExprStmt)
	if !ok {
		return nil
	}
	a, ok := st.Expr.(*syntax.Assign)
	if !ok || a.ByRef || a.Op.Kind != syntax.TEqual {
		return nil
	}
	return a
}

func only(s syntax.Stmt) syntax.Stmt {
	if b, ok := s.(*syntax.Block); ok {
		if len(b.Stmts) != 1 {
			return nil
		}
		return b.Stmts[0]
	}
	return s
}

func callable(n syntax.Node) (*syntax.Block, []*syntax.Param, bool) {
	switch f := n.(type) {
	case *syntax.Function:
		return f.Body, f.Params, f.ByRef
	case *syntax.Method:
		return f.Body, f.Params, f.ByRef
	case *syntax.Closure:
		return f.Body, f.Params, f.ByRef
	}
	return nil, nil, true
}

func queryIndex(e syntax.Expr, name, raw string) bool {
	d, ok := e.(*syntax.ArrayDimFetch)
	if !ok || d.Curly || variable(d.Var) != name {
		return false
	}
	i, ok := d.Dim.(*syntax.Literal)
	return ok && i.LitKind == syntax.LitInt && i.Raw == raw
}

func loopIndex(loop *syntax.For, query, start, end string) string {
	if len(loop.Init) != 1 || len(loop.Cond) != 1 || len(loop.Loop) != 1 {
		return ""
	}
	init, ok := loop.Init[0].(*syntax.Assign)
	if !ok || init.ByRef || init.Op.Kind != syntax.TEqual || !queryIndex(init.Value, query, start) {
		return ""
	}
	index := variable(init.Var)
	cond, ok := loop.Cond[0].(*syntax.Binary)
	if !ok || cond.Op.Kind != syntax.TIsSmallerOrEqual || variable(cond.Left) != index || !queryIndex(cond.Right, query, end) {
		return ""
	}
	step, ok := loop.Loop[0].(*syntax.IncDec)
	if !ok || step.Op.Kind != syntax.TInc || variable(step.Var) != index {
		return ""
	}
	return index
}

func (rule) Check(ctx *analysis.Context, n syntax.Node) {
	body, params, byRef := callable(n)
	if byRef || body == nil || len(body.Stmts) != 3 || len(params) != 2 {
		return
	}
	for _, p := range params {
		if p.ByRef || p.Variadic || p.Default != nil || p.Var == nil {
			return
		}
		typ, ok := p.Type.(*syntax.Name)
		if !ok || !strings.EqualFold(typ.Value, "array") {
			return
		}
	}
	matrix, queries := params[0].Var.Name, params[1].Var.Name
	init := assign(body.Stmts[0])
	if init == nil {
		return
	}
	empty, ok := init.Value.(*syntax.Array)
	if !ok || len(empty.Items) != 0 {
		return
	}
	out := variable(init.Var)
	outer, ok := body.Stmts[1].(*syntax.Foreach)
	if !ok || outer.ByRef || outer.Key != nil || variable(outer.Expr) != queries {
		return
	}
	query := variable(outer.Value)
	queryBody, ok := outer.Body.(*syntax.Block)
	if !ok || len(queryBody.Stmts) != 3 {
		return
	}
	zero := assign(queryBody.Stmts[0])
	if zero == nil {
		return
	}
	literal, ok := zero.Value.(*syntax.Literal)
	if !ok || literal.LitKind != syntax.LitInt || literal.Raw != "0" {
		return
	}
	sum := variable(zero.Var)
	rows, ok := queryBody.Stmts[1].(*syntax.For)
	if !ok {
		return
	}
	row := loopIndex(rows, query, "0", "2")
	if row == "" {
		return
	}
	cols, ok := only(rows.Body).(*syntax.For)
	if !ok {
		return
	}
	col := loopIndex(cols, query, "1", "3")
	if col == "" {
		return
	}
	addition, ok := only(cols.Body).(*syntax.ExprStmt)
	if !ok {
		return
	}
	add, ok := addition.Expr.(*syntax.Assign)
	if !ok || add.ByRef || add.Op.Kind != syntax.TPlusEqual || variable(add.Var) != sum {
		return
	}
	cell, ok := add.Value.(*syntax.ArrayDimFetch)
	if !ok || cell.Curly || variable(cell.Dim) != col {
		return
	}
	matrixRow, ok := cell.Var.(*syntax.ArrayDimFetch)
	if !ok || matrixRow.Curly || variable(matrixRow.Var) != matrix || variable(matrixRow.Dim) != row {
		return
	}
	appendValue := assign(queryBody.Stmts[2])
	if appendValue == nil || variable(appendValue.Value) != sum {
		return
	}
	destination, ok := appendValue.Var.(*syntax.ArrayDimFetch)
	if !ok || destination.Curly || destination.Dim != nil || variable(destination.Var) != out {
		return
	}
	ret, ok := body.Stmts[2].(*syntax.Return)
	if !ok || variable(ret.Expr) != out {
		return
	}
	roles := map[string]bool{}
	for _, name := range []string{matrix, queries, out, query, sum, row, col} {
		if name == "" || name == "this" || syntax.Superglobal(name) || roles[name] {
			return
		}
		roles[name] = true
	}
	if closure, ok := n.(*syntax.Closure); ok {
		for _, use := range closure.Uses {
			if use.ByRef || use.Var == nil || roles[use.Var.Name] {
				return
			}
		}
	}
	ctx.ReportNode(outer, message, fix(ctx, n, body, matrix, queries)...)
}

func fix(ctx *analysis.Context, scope syntax.Node, body *syntax.Block, matrix, queries string) []diagnostic.Fix {
	if ctx.PHP.Below(phpversion.PHP80) || astquery.HasComment(ctx.File, body.Span()) || observableFile(ctx.File) {
		return nil
	}
	p := "$" + freshPrefix(scope)
	clear := make([]string, 0, len(suffixes))
	for _, suffix := range suffixes {
		clear = append(clear, p+suffix)
	}
	old := string(ctx.File.Src[body.Span().Start:body.Span().End])
	fallback := "unset(" + strings.Join(clear, ",") + ");" + old[1:len(old)-1]
	template := `{
@P@Rows = \count($@MATRIX@);
if (@P@Rows === 0 || @P@Rows === \PHP_INT_MAX || \count($@QUERIES@) < 2) {@FALLBACK@}
@P@Cols = 0;@P@RowIndex = 0;@P@Total = 0;
foreach ($@MATRIX@ as @P@RowKey => @P@MatrixRow) {
if (@P@RowKey !== @P@RowIndex || !\is_array(@P@MatrixRow) || \ReflectionReference::fromArrayElement($@MATRIX@, @P@RowKey) !== null) {@FALLBACK@}
if (@P@RowIndex === 0) {
@P@Cols = \count(@P@MatrixRow);
if (@P@Cols === 0 || @P@Cols === \PHP_INT_MAX || (@P@Rows === 1 && @P@Cols === 1) || @P@Rows + 1 > \intdiv(\PHP_INT_MAX, @P@Cols + 1)) {@FALLBACK@}
} elseif (\count(@P@MatrixRow) !== @P@Cols) {@FALLBACK@}
@P@ColIndex = 0;
foreach (@P@MatrixRow as @P@ColKey => @P@Value) {
if (@P@ColKey !== @P@ColIndex || !\is_int(@P@Value) || @P@Value < 0 || \ReflectionReference::fromArrayElement(@P@MatrixRow, @P@ColKey) !== null || @P@Value > \PHP_INT_MAX - @P@Total) {@FALLBACK@}
@P@Total += @P@Value;@P@ColIndex++;
}
@P@RowIndex++;
}
foreach ($@QUERIES@ as @P@Key => @P@Query) {
if (!\is_array(@P@Query) || \count(@P@Query) !== 4 || !\array_key_exists(0, @P@Query) || !\array_key_exists(1, @P@Query) || !\array_key_exists(2, @P@Query) || !\array_key_exists(3, @P@Query) || !\is_int(@P@Query[0]) || !\is_int(@P@Query[1]) || !\is_int(@P@Query[2]) || !\is_int(@P@Query[3]) || @P@Query[0] < 0 || @P@Query[1] < 0 || @P@Query[0] > @P@Query[2] || @P@Query[1] > @P@Query[3] || @P@Query[2] >= @P@Rows || @P@Query[3] >= @P@Cols || \ReflectionReference::fromArrayElement($@QUERIES@, @P@Key) !== null || \ReflectionReference::fromArrayElement(@P@Query, 0) !== null || \ReflectionReference::fromArrayElement(@P@Query, 1) !== null || \ReflectionReference::fromArrayElement(@P@Query, 2) !== null || \ReflectionReference::fromArrayElement(@P@Query, 3) !== null) {@FALLBACK@}
}
@P@Prefix = \array_fill(0, @P@Rows + 1, \array_fill(0, @P@Cols + 1, 0));
for (@P@Row = 0; @P@Row < @P@Rows; @P@Row++) {
@P@Running = 0;
for (@P@Col = 0; @P@Col < @P@Cols; @P@Col++) {@P@Running += $@MATRIX@[@P@Row][@P@Col];@P@Prefix[@P@Row + 1][@P@Col + 1] = @P@Running + @P@Prefix[@P@Row][@P@Col + 1];}
}
@P@Result = array();
foreach ($@QUERIES@ as @P@Query) {
@P@EndRow = @P@Query[2] + 1;@P@EndCol = @P@Query[3] + 1;
@P@Upper = @P@Prefix[@P@EndRow][@P@EndCol] - @P@Prefix[@P@Query[0]][@P@EndCol];
@P@Lower = @P@Prefix[@P@EndRow][@P@Query[1]] - @P@Prefix[@P@Query[0]][@P@Query[1]];
@P@Result[] = @P@Upper - @P@Lower;
}
return @P@Result;
}`
	text := strings.NewReplacer("@P@", p, "@MATRIX@", matrix, "@QUERIES@", queries, "@FALLBACK@", fallback).Replace(template)
	return []diagnostic.Fix{{Title: "Answer rectangles from checked two-dimensional prefix sums", Risky: true, Edits: func() []diagnostic.TextEdit { return []diagnostic.TextEdit{{Span: body.Span(), NewText: text}} }}}
}

type fileMemo struct{}

func observableFile(file *syntax.File) bool {
	return file.Memo(fileMemo{}, func() any {
		found := false
		syntax.Inspect(file, func(n syntax.Node) bool {
			if magic, ok := n.(*syntax.MagicConst); ok && magic.Token.Kind == syntax.TLine {
				found = true
			}
			if d, ok := n.(*syntax.Declare); ok {
				for _, item := range d.Items {
					if item.Key != nil && strings.EqualFold(item.Key.Value, "ticks") {
						found = true
					}
				}
			}
			return !found
		})
		return found
	}).(bool)
}

var suffixes = [...]string{"Rows", "Cols", "RowIndex", "Total", "RowKey", "MatrixRow", "ColIndex", "ColKey", "Value", "Key", "Query", "Prefix", "Row", "Running", "Col", "Result", "EndRow", "EndCol", "Upper", "Lower"}

func freshPrefix(scope syntax.Node) string {
	names := map[string]bool{}
	syntax.Inspect(scope, func(n syntax.Node) bool {
		if v, ok := n.(*syntax.Variable); ok {
			names[v.Name] = true
		}
		return true
	})
	for i := 0; ; i++ {
		stem := "__custosRectangle"
		if i > 0 {
			stem += fmt.Sprint(i)
		}
		occupied := false
		for _, suffix := range suffixes {
			if names[stem+suffix] {
				occupied = true
				break
			}
		}
		if !occupied {
			return stem
		}
	}
}
