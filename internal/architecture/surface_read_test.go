package architecture

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// declarationLines lists the exported declarations of one file.
func declarationLines(file *ast.File) []string {
	var lines []string

	for _, decl := range file.Decls {
		switch current := decl.(type) {
		case *ast.FuncDecl:
			lines = append(lines, funcLines(current)...)
		case *ast.GenDecl:
			lines = append(lines, specLines(current)...)
		}
	}

	return lines
}

// funcLines lists a function, or a method when both it and its receiver are
// exported.
func funcLines(decl *ast.FuncDecl) []string {
	if decl.Recv == nil {
		if ast.IsExported(decl.Name.Name) {
			return []string{"func " + decl.Name.Name + signature(decl.Type)}
		}

		return nil
	}

	owner := receiverName(decl.Recv)
	if !ast.IsExported(owner) || !ast.IsExported(decl.Name.Name) {
		return nil
	}

	return []string{"method " + owner + "." + decl.Name.Name + " " + types.ExprString(decl.Type)}
}

// signature prints the signature of a function with its type parameters.
func signature(decl *ast.FuncType) string {
	return typeParameters(decl.TypeParams) + strings.TrimPrefix(types.ExprString(decl), "func")
}

// receiverName returns the name of the type a method is declared on.
func receiverName(recv *ast.FieldList) string {
	if len(recv.List) == 0 {
		return ""
	}

	name := recv.List[0].Type

	for {
		switch current := name.(type) {
		case *ast.StarExpr:
			name = current.X
		case *ast.IndexExpr:
			name = current.X
		case *ast.IndexListExpr:
			name = current.X
		case *ast.Ident:
			return current.Name
		default:
			return ""
		}
	}
}

// typeParameters prints the type parameters of a declaration, or nothing.
func typeParameters(list *ast.FieldList) string {
	if list == nil {
		return ""
	}

	var parts []string

	for _, field := range list.List {
		var names []string

		for _, name := range field.Names {
			names = append(names, name.Name)
		}

		parts = append(parts, strings.Join(names, ", ")+" "+types.ExprString(field.Type))
	}

	return "[" + strings.Join(parts, ", ") + "]"
}

// specLines lists the exported specs of a type, constant or variable
// declaration; an import declaration has none.
func specLines(decl *ast.GenDecl) []string {
	var lines []string

	for _, spec := range decl.Specs {
		switch current := spec.(type) {
		case *ast.TypeSpec:
			lines = append(lines, typeLines(current)...)
		case *ast.ValueSpec:
			lines = append(lines, valueLines(decl.Tok, current)...)
		}
	}

	return lines
}

// typeLines lists an exported type and, for a struct or an interface, its
// exported members.
func typeLines(spec *ast.TypeSpec) []string {
	if !ast.IsExported(spec.Name.Name) {
		return nil
	}

	name := spec.Name.Name + typeParameters(spec.TypeParams)

	switch current := spec.Type.(type) {
	case *ast.StructType:
		return append([]string{"struct " + name}, fieldLines(spec.Name.Name, current.Fields, "field")...)
	case *ast.InterfaceType:
		return append([]string{"interface " + name}, fieldLines(spec.Name.Name, current.Methods, "imethod")...)
	default:
		return []string{typeLine(spec, name)}
	}
}

// typeLine prints a plain type, or an alias with its equals sign.
func typeLine(spec *ast.TypeSpec, name string) string {
	if spec.Assign.IsValid() {
		return "alias " + name + " = " + types.ExprString(spec.Type)
	}

	return "type " + name + " " + types.ExprString(spec.Type)
}

// fieldLines lists the exported members of a struct or an interface: their
// names with their type, and the embedded exported types.
func fieldLines(owner string, fields *ast.FieldList, kind string) []string {
	var lines []string

	for _, field := range fields.List {
		if len(field.Names) == 0 {
			if embedded, ok := embedName(field.Type); ok {
				lines = append(lines, "embed "+owner+"."+embedded)
			}

			continue
		}

		for _, name := range field.Names {
			if ast.IsExported(name.Name) {
				lines = append(lines, kind+" "+owner+"."+name.Name+" "+memberType(field))
			}
		}
	}

	return lines
}

// embedName prints an embedded type when its name is exported.
func embedName(target ast.Expr) (string, bool) {
	return types.ExprString(target), exportedBase(target)
}

// exportedBase decides whether the type name at the heart of an embedded
// type is exported.
func exportedBase(target ast.Expr) bool {
	var base ast.Expr = target

	for {
		switch current := base.(type) {
		case *ast.StarExpr:
			base = current.X
		case *ast.IndexExpr:
			base = current.X
		case *ast.IndexListExpr:
			base = current.X
		case *ast.SelectorExpr:
			return ast.IsExported(current.Sel.Name)
		case *ast.Ident:
			return ast.IsExported(current.Name)
		default:
			return false
		}
	}
}

// memberType prints the type of a field, with its tag when it has one, and
// the full signature of an interface method.
func memberType(field *ast.Field) string {
	if field.Tag != nil {
		return types.ExprString(field.Type) + " " + field.Tag.Value
	}

	return types.ExprString(field.Type)
}

// valueLines lists the exported names of a constant or variable declaration
// with their type when they state one.
func valueLines(tok token.Token, spec *ast.ValueSpec) []string {
	var lines []string

	for _, name := range spec.Names {
		if !ast.IsExported(name.Name) {
			continue
		}

		line := tok.String() + " " + name.Name
		if spec.Type != nil {
			line += " " + types.ExprString(spec.Type)
		}

		lines = append(lines, line)
	}

	return lines
}
