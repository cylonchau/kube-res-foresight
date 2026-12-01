package api

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The console says in Chinese what the API answers in English: every message of an error written in the API and in its error codes has an
// entry in web/src/utils/message-templates.ts, keyed by the text as it is written here (the %s and %d of a format kept). The test reads
// the console's sources and is skipped where they are not checked out.
func TestAPIMessagesHaveChinese(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "web", "src", "utils", "message-templates.ts"))
	if os.IsNotExist(err) {
		t.Skip("the web console is not checked out")
	}
	require.NoError(t, err)
	templates := string(data)

	var files []string
	for _, dir := range []string{".", filepath.Join("..", "..", "query")} {
		found, err := filepath.Glob(filepath.Join(dir, "*.go"))
		require.NoError(t, err)
		files = append(files, found...)
	}
	checked := 0
	fset := token.NewFileSet()
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(fset, file, nil, 0)
		require.NoError(t, err)
		ast.Inspect(parsed, func(n ast.Node) bool {
			var message ast.Expr
			switch v := n.(type) {
			case *ast.CallExpr:
				if f, ok := v.Fun.(*ast.SelectorExpr); ok && len(v.Args) > 0 {
					if pkg, ok := f.X.(*ast.Ident); ok && (pkg.Name == "errors" && f.Sel.Name == "New" || pkg.Name == "fmt" && f.Sel.Name == "Errorf") {
						message = v.Args[0]
					}
				}
			case *ast.KeyValueExpr:
				if key, ok := v.Key.(*ast.Ident); ok && key.Name == "Message" {
					message = v.Value
				}
			}
			text, ok := literal(message)
			// a format that is little more than what it wraps ("%s: %w") has no words to translate
			if !ok || len(strings.Fields(text)) < 3 {
				return true
			}
			checked++
			assert.True(t, strings.Contains(templates, "'"+text+"'") || strings.Contains(templates, `"`+text+`"`), "%s: no Chinese for %q", fset.Position(message.Pos()), text)
			return true
		})
	}
	assert.Greater(t, checked, 100)
}

// literal is the text of a string written in the code, whole: a literal or literals joined with +.
func literal(e ast.Expr) (string, bool) {
	switch v := e.(type) {
	case *ast.BasicLit:
		if v.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(v.Value)
		return s, err == nil
	case *ast.BinaryExpr:
		a, okA := literal(v.X)
		b, okB := literal(v.Y)
		return a + b, v.Op == token.ADD && okA && okB
	}
	return "", false
}
