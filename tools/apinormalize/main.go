// Command apinormalize makes goctl's generated route-group order deterministic.
// It runs only after generation; the API DSL remains the source of every route.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"sort"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "apinormalize:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: apinormalize <generated-routes.go>")
	}
	source, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	normalized, err := normalize(source)
	if err != nil {
		return err
	}
	if bytes.Equal(source, normalized) {
		return nil
	}
	info, err := os.Stat(args[0])
	if err != nil {
		return err
	}
	return os.WriteFile(args[0], normalized, info.Mode().Perm())
}

func normalize(source []byte) ([]byte, error) {
	positions := token.NewFileSet()
	file, err := parser.ParseFile(positions, "routes.go", source, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	registration, err := findRegistration(file)
	if err != nil {
		return nil, err
	}
	groups, err := routeGroups(source, positions, file, registration)
	if err != nil {
		return nil, err
	}
	sort.Strings(groups)
	start := positions.Position(registration.Body.Lbrace).Offset + 1
	end := positions.Position(registration.Body.Rbrace).Offset
	var out bytes.Buffer
	out.Write(source[:start])
	out.WriteByte('\n')
	out.WriteString(strings.Join(groups, "\n"))
	out.WriteByte('\n')
	out.Write(source[end:])
	return format.Source(out.Bytes())
}

func findRegistration(file *ast.File) (*ast.FuncDecl, error) {
	var found *ast.FuncDecl
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Name.Name != "RegisterHandlers" {
			continue
		}
		if found != nil || function.Recv != nil || function.Body == nil {
			return nil, errors.New("expected exactly one top-level RegisterHandlers function with a body")
		}
		found = function
	}
	if found == nil {
		return nil, errors.New("RegisterHandlers function not found")
	}
	return found, nil
}

func routeGroups(source []byte, positions *token.FileSet, file *ast.File, registration *ast.FuncDecl) ([]string, error) {
	groups := make([]string, 0, len(registration.Body.List))
	for _, statement := range registration.Body.List {
		if !isRouteGroup(statement) {
			return nil, fmt.Errorf("unsupported RegisterHandlers statement %T; expected server.AddRoutes(...) expression", statement)
		}
		start, end := positions.Position(statement.Pos()).Offset, positions.Position(statement.End()).Offset
		groups = append(groups, string(source[start:end]))
	}
	// Comments inside calls are preserved verbatim. Refuse unattached comments
	// rather than silently dropping or moving their association with a group.
	for _, comment := range file.Comments {
		if comment.Pos() > registration.Body.Lbrace && comment.End() < registration.Body.Rbrace && !insideRouteGroup(comment, registration.Body.List) {
			return nil, errors.New("unsupported comment between RegisterHandlers route groups")
		}
	}
	return groups, nil
}

func isRouteGroup(statement ast.Stmt) bool {
	expression, ok := statement.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := expression.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	method, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || method.Sel.Name != "AddRoutes" {
		return false
	}
	receiver, ok := method.X.(*ast.Ident)
	return ok && receiver.Name == "server"
}

func insideRouteGroup(comment *ast.CommentGroup, statements []ast.Stmt) bool {
	for _, statement := range statements {
		if comment.Pos() >= statement.Pos() && comment.End() <= statement.End() {
			return true
		}
	}
	return false
}
