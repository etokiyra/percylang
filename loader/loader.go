// Package loader loads a Percy program together with the modules it imports.
//
// It performs file access, lexical analysis, and parsing for every source file
// in a program, and resolves import paths. It does not perform semantic
// analysis; the checker consumes the modules it returns.
//
// Import paths are resolved relative to the directory of the file that contains
// the import, and canonicalized to absolute paths. A module is loaded at most
// once, keyed by its canonical path, so import cycles terminate. Import paths
// that resolve outside the root source file's directory are rejected.
package loader

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"percy/lexer"
	"percy/parser"
)

// Error describes a failure to load a module. Path is the module's path and, for
// a failure inside a source file, Line and Column give its position.
type Error struct {
	Path    string
	Line    int
	Column  int
	Message string
}

// Error implements the error interface, formatting the position as path:line:col.
func (e *Error) Error() string {
	switch {
	case e.Path != "" && e.Line > 0:
		return fmt.Sprintf("%s:%d:%d: %s", e.Path, e.Line, e.Column, e.Message)
	case e.Path != "":
		return fmt.Sprintf("%s: %s", e.Path, e.Message)
	default:
		return e.Message
	}
}

// standardImportPrefix marks a standard-library import, and packageImportPrefix
// marks a package import resolved through the project's vendor tree.
const (
	standardImportPrefix = "std/"
	packageImportPrefix  = "pkg/"
)

// Load parses the module at rootPath together with the modules it imports,
// directly or indirectly. The returned slice has the root module first, and
// imported modules follow in depth-first import order. Each module's ID is its
// index in the slice.
//
// An import whose path begins with "std/" is a standard-library import. It is
// resolved against the standard-library root rather than the importing file's
// directory, and is exempt from the program's root-directory containment rule,
// but stays contained by the standard-library root itself. The root is chosen
// once per load: PERCY_STD_ROOT when set, otherwise the nearest "std" directory
// at or above the root source file, otherwise a directory beside the compiler
// executable, and finally the per-user install locations under $HOME.
func Load(rootPath string) ([]*parser.Module, error) {
	root, err := canonicalPath(rootPath)
	if err != nil {
		return nil, &Error{Path: rootPath, Message: err.Error()}
	}

	state := &loadState{
		rootDirectory: filepath.Dir(root),
		loaded:        map[string]*parser.Module{},
	}
	if _, err := state.load(root, 0, state.rootDirectory, "root directory"); err != nil {
		return nil, err
	}
	return state.modules, nil
}

// loadState carries the state of one Load call: the resolution root, the
// standard-library root once it is needed, the project vendor root once a
// package import appears, and the modules loaded so far.
type loadState struct {
	rootDirectory  string
	modules        []*parser.Module
	loaded         map[string]*parser.Module
	stdRoot        string
	stdResolved    bool
	stdError       error
	vendorRoot     string
	vendorResolved bool
	vendorError    error
}

// load loads the module at the canonical path path, assigning it the given ID,
// and then loads the modules it imports. allowedRoot is the directory the path
// must stay inside; rootKind names that root in the containment diagnostic. It
// is a no-op if path was already loaded, which is what makes import cycles
// terminate.
func (l *loadState) load(path string, id int, allowedRoot string, rootKind string) (*parser.Module, error) {
	if existing, ok := l.loaded[path]; ok {
		return existing, nil
	}
	if !withinDirectory(allowedRoot, path) {
		return nil, &Error{Path: path, Message: outsideRootMessage(allowedRoot, rootKind)}
	}

	source, err := os.ReadFile(path)
	if err != nil {
		return nil, &Error{Path: path, Message: fmt.Sprintf("cannot read source file: %v", err)}
	}

	tokens, err := lexer.Lex(string(source))
	if err != nil {
		return nil, wrapFrontendError(path, err)
	}

	program, err := parser.Parse(tokens)
	if err != nil {
		return nil, wrapFrontendError(path, err)
	}

	module := &parser.Module{Path: path, ID: id, Program: program, TrustedIntrinsics: rootKind == "standard library root"}
	// Register the module before loading its imports so that a cycle back to
	// this module resolves to the module already in progress.
	l.loaded[path] = module
	l.modules = append(l.modules, module)

	directory := filepath.Dir(path)
	for _, declaration := range program.Declarations {
		importDeclaration, ok := declaration.(*parser.ImportDecl)
		if !ok || importDeclaration == nil {
			continue
		}

		importPath, importRoot, importKind, err := l.resolveImport(directory, importDeclaration.Path, allowedRoot, rootKind)
		if err != nil {
			return nil, &Error{
				Path:    path,
				Line:    importDeclaration.At.Line,
				Column:  importDeclaration.At.Column,
				Message: err.Error(),
			}
		}
		if _, err := l.load(importPath, len(l.modules), importRoot, importKind); err != nil {
			return nil, err
		}
	}

	return module, nil
}

// resolveImport canonicalizes one import path and returns the path to load, the
// directory it must stay inside, and the name of that root for diagnostics. A
// "std/" import resolves against the standard-library root, a "pkg/" import
// against the project's vendor tree, and every other import relative to the
// importing file while staying inside the current root.
func (l *loadState) resolveImport(directory, importPath, allowedRoot, rootKind string) (string, string, string, error) {
	if strings.HasPrefix(importPath, standardImportPrefix) {
		root, err := l.findStandardRoot()
		if err != nil {
			return "", "", "", fmt.Errorf("cannot resolve standard library import %q: %v", importPath, err)
		}
		suffix := strings.TrimPrefix(importPath, standardImportPrefix)
		resolved, err := canonicalPath(filepath.Join(root, suffix))
		if err != nil {
			return "", "", "", fmt.Errorf("cannot resolve standard library import %q: %v", importPath, err)
		}
		return resolved, root, "standard library root", nil
	}
	if strings.HasPrefix(importPath, packageImportPrefix) {
		resolved, packageRoot, err := l.resolvePackageImport(importPath)
		if err != nil {
			return "", "", "", err
		}
		return resolved, packageRoot, "package root", nil
	}
	resolved, err := canonicalPath(filepath.Join(directory, importPath))
	if err != nil {
		return "", "", "", fmt.Errorf("cannot resolve import %q: %v", importPath, err)
	}
	return resolved, allowedRoot, rootKind, nil
}

// resolvePackageImport maps "pkg/<name>" to <vendor>/<name>/src/lib.pcy and
// "pkg/<name>/<relative>" to <vendor>/<name>/src/<relative>.
func (l *loadState) resolvePackageImport(importPath string) (string, string, error) {
	vendor, err := l.findVendorRoot()
	if err != nil {
		return "", "", fmt.Errorf("cannot resolve package import %q: %v", importPath, err)
	}
	suffix := strings.TrimPrefix(importPath, packageImportPrefix)
	if suffix == "" {
		return "", "", fmt.Errorf("cannot resolve package import %q: missing package name", importPath)
	}
	slash := strings.IndexByte(suffix, '/')
	name := suffix
	relative := ""
	if slash >= 0 {
		name = suffix[:slash]
		relative = suffix[slash+1:]
	}
	if !validPackageName(name) {
		return "", "", fmt.Errorf("cannot resolve package import %q: invalid package name %q", importPath, name)
	}
	packageRoot, err := canonicalPath(filepath.Join(vendor, name))
	if err != nil {
		return "", "", fmt.Errorf("cannot resolve package import %q: %v", importPath, err)
	}
	target := filepath.Join(packageRoot, "src", "lib.pcy")
	if relative != "" {
		target = filepath.Join(packageRoot, "src", relative)
	}
	resolved, err := canonicalPath(target)
	if err != nil {
		return "", "", fmt.Errorf("cannot resolve package import %q: %v", importPath, err)
	}
	if !withinDirectory(packageRoot, resolved) {
		return "", "", fmt.Errorf("package import %q resolves outside package %s", importPath, packageRoot)
	}
	return resolved, packageRoot, nil
}

// validPackageName applies the manifest package-name rule to a package import.
func validPackageName(name string) bool {
	if len(name) == 0 || len(name) > 64 {
		return false
	}
	if name[0] < 'a' || name[0] > 'z' {
		return false
	}
	for index := 1; index < len(name); index++ {
		character := name[index]
		if !(character >= 'a' && character <= 'z') &&
			!(character >= '0' && character <= '9') &&
			character != '_' && character != '-' {
			return false
		}
	}
	last := name[len(name)-1]
	return last != '-' && last != '_'
}

// findVendorRoot discovers the project vendor directory once per load by
// searching upward from the root source directory for purr.toml.
func (l *loadState) findVendorRoot() (string, error) {
	if l.vendorResolved {
		return l.vendorRoot, l.vendorError
	}
	l.vendorResolved = true
	for directory := l.rootDirectory; ; {
		if info, err := os.Stat(filepath.Join(directory, "purr.toml")); err == nil && !info.IsDir() {
			vendor, err := canonicalPath(filepath.Join(directory, "vendor"))
			if err != nil {
				l.vendorError = err
				return "", err
			}
			info, err := os.Stat(vendor)
			if err != nil || !info.IsDir() {
				l.vendorError = fmt.Errorf("package vendor root %s is not a directory", vendor)
				return "", l.vendorError
			}
			l.vendorRoot = vendor
			return vendor, nil
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			break
		}
		directory = parent
	}
	l.vendorError = fmt.Errorf("no purr.toml found above %s", l.rootDirectory)
	return "", l.vendorError
}

// outsideRootMessage names the root a rejected import escaped.
func outsideRootMessage(root, kind string) string {
	return fmt.Sprintf("import resolves outside the %s %s", kind, root)
}

// findStandardRoot discovers the standard-library root once per load. The order
// is deterministic and shared with the Percy-written loader: PERCY_STD_ROOT,
// the nearest "std" directory at or above the root source, the compiler
// executable's directory, and the per-user install directories.
func (l *loadState) findStandardRoot() (string, error) {
	if l.stdResolved {
		return l.stdRoot, l.stdError
	}
	l.stdResolved = true

	if configured := strings.TrimSpace(os.Getenv("PERCY_STD_ROOT")); configured != "" {
		root, err := canonicalPath(configured)
		if err != nil {
			l.stdError = err
			return "", err
		}
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			l.stdError = fmt.Errorf("standard library root %s is not a directory", root)
			return "", l.stdError
		}
		l.stdRoot = root
		return l.stdRoot, nil
	}

	for directory := l.rootDirectory; ; {
		if candidate, ok := existingDirectory(filepath.Join(directory, "std")); ok {
			l.stdRoot = candidate
			return l.stdRoot, nil
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			break
		}
		directory = parent
	}

	if executable, err := os.Executable(); err == nil {
		executableDirectory := filepath.Dir(executable)
		for _, relative := range []string{
			"std",
			filepath.Join("..", "lib", "percy", "std"),
			filepath.Join("..", "share", "percy", "std"),
		} {
			if candidate, ok := existingDirectory(filepath.Join(executableDirectory, relative)); ok {
				l.stdRoot = candidate
				return l.stdRoot, nil
			}
		}
	}

	if home, err := os.UserHomeDir(); err == nil {
		for _, relative := range []string{
			filepath.Join(".local", "lib", "percy", "std"),
			filepath.Join(".local", "share", "percy", "std"),
		} {
			if candidate, ok := existingDirectory(filepath.Join(home, relative)); ok {
				l.stdRoot = candidate
				return l.stdRoot, nil
			}
		}
	}

	l.stdError = fmt.Errorf("standard library root not found; set PERCY_STD_ROOT or install std beside the compiler")
	return "", l.stdError
}

// existingDirectory returns the canonical form of path when it is a directory.
func existingDirectory(path string) (string, bool) {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return "", false
	}
	canonical, err := canonicalPath(path)
	if err != nil {
		return "", false
	}
	return canonical, true
}

// canonicalPath returns an absolute, cleaned path.
func canonicalPath(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.Clean(absolute), nil
}

// withinDirectory reports whether path is directory or lies inside it.
func withinDirectory(directory, path string) bool {
	relative, err := filepath.Rel(directory, path)
	if err != nil {
		return false
	}
	if relative == "." {
		return true
	}
	separator := string(filepath.Separator)
	return relative != ".." && !strings.HasPrefix(relative, ".."+separator)
}

// wrapFrontendError attaches a module path to a lexer or parser error.
func wrapFrontendError(path string, err error) error {
	if lexical, ok := err.(*lexer.Error); ok {
		return &Error{Path: path, Line: lexical.Line, Column: lexical.Column, Message: lexical.Message}
	}
	if syntax, ok := err.(*parser.Error); ok {
		return &Error{Path: path, Line: syntax.Line, Column: syntax.Column, Message: syntax.Message}
	}
	return &Error{Path: path, Message: err.Error()}
}
