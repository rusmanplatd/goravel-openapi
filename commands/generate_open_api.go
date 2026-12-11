package commands

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/goravel/framework/contracts/config"
	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"
)

type GenerateOpenApi struct {
	config config.Config
}

func NewGenerateOpenApi(cfg config.Config) *GenerateOpenApi {
	return &GenerateOpenApi{config: cfg}
}

func (r *GenerateOpenApi) getString(key, defaultValue string) string {
	if r.config != nil {
		return r.config.GetString(key, defaultValue)
	}
	return defaultValue
}

// Signature The name and signature of the console command.
func (r *GenerateOpenApi) Signature() string {
	return "openapi:generate"
}

// Description The console command description.
func (r *GenerateOpenApi) Description() string {
	return "Generate OpenAPI 3.0 documentation"
}

// Extend The console command extend.
func (r *GenerateOpenApi) Extend() command.Extend {
	return command.Extend{Category: "openapi"}
}

// OpenAPI 3.0 specification structure
type OpenAPI struct {
	OpenAPI    string                `json:"openapi" yaml:"openapi"`
	Info       Info                  `json:"info" yaml:"info"`
	Servers    []Server              `json:"servers" yaml:"servers"`
	Paths      map[string]PathItem   `json:"paths" yaml:"paths"`
	Components Components            `json:"components" yaml:"components"`
	Security   []map[string][]string `json:"security" yaml:"security"`
	Tags       []Tag                 `json:"tags" yaml:"tags"`
}

type Info struct {
	Title       string  `json:"title" yaml:"title"`
	Description string  `json:"description" yaml:"description"`
	Version     string  `json:"version" yaml:"version"`
	Contact     Contact `json:"contact" yaml:"contact"`
}

type Contact struct {
	Name  string `json:"name" yaml:"name"`
	Email string `json:"email" yaml:"email"`
	URL   string `json:"url" yaml:"url"`
}

type Server struct {
	URL         string `json:"url" yaml:"url"`
	Description string `json:"description" yaml:"description"`
}

type PathItem struct {
	Get     *Operation `json:"get,omitempty" yaml:"get,omitempty"`
	Post    *Operation `json:"post,omitempty" yaml:"post,omitempty"`
	Put     *Operation `json:"put,omitempty" yaml:"put,omitempty"`
	Delete  *Operation `json:"delete,omitempty" yaml:"delete,omitempty"`
	Patch   *Operation `json:"patch,omitempty" yaml:"patch,omitempty"`
	Head    *Operation `json:"head,omitempty" yaml:"head,omitempty"`
	Options *Operation `json:"options,omitempty" yaml:"options,omitempty"`
}

type Operation struct {
	Tags        []string              `json:"tags" yaml:"tags"`
	Summary     string                `json:"summary" yaml:"summary"`
	Description string                `json:"description" yaml:"description"`
	OperationID string                `json:"operationId" yaml:"operationId"`
	Parameters  []Parameter           `json:"parameters,omitempty" yaml:"parameters,omitempty"`
	RequestBody *RequestBody          `json:"requestBody,omitempty" yaml:"requestBody,omitempty"`
	Responses   map[string]Response   `json:"responses" yaml:"responses"`
	Security    []map[string][]string `json:"security" yaml:"security"`
	Deprecated  bool                  `json:"deprecated,omitempty" yaml:"deprecated,omitempty"`
}

type Parameter struct {
	Name        string `json:"name" yaml:"name"`
	In          string `json:"in" yaml:"in"`
	Description string `json:"description" yaml:"description"`
	Required    bool   `json:"required" yaml:"required"`
	Schema      Schema `json:"schema" yaml:"schema"`
}

type RequestBody struct {
	Description string               `json:"description" yaml:"description"`
	Required    bool                 `json:"required" yaml:"required"`
	Content     map[string]MediaType `json:"content" yaml:"content"`
}

type ExampleObject struct {
	Summary       string `json:"summary,omitempty" yaml:"summary,omitempty"`
	Description   string `json:"description,omitempty" yaml:"description,omitempty"`
	Value         any    `json:"value,omitempty" yaml:"value,omitempty"`
	ExternalValue string `json:"externalValue,omitempty" yaml:"externalValue,omitempty"`
}

type MediaType struct {
	Schema   Schema                   `json:"schema" yaml:"schema"`
	Example  any                      `json:"example,omitempty" yaml:"example,omitempty"`
	Examples map[string]ExampleObject `json:"examples,omitempty" yaml:"examples,omitempty"`
}

type Response struct {
	Description string               `json:"description" yaml:"description"`
	Content     map[string]MediaType `json:"content,omitempty" yaml:"content,omitempty"`
}

type Schema struct {
	Type                 string            `json:"type,omitempty" yaml:"type,omitempty"`
	Format               string            `json:"format,omitempty" yaml:"format,omitempty"`
	Description          string            `json:"description,omitempty" yaml:"description,omitempty"`
	Example              any               `json:"example,omitempty" yaml:"example,omitempty"`
	Properties           map[string]Schema `json:"properties,omitempty" yaml:"properties,omitempty"`
	Required             []string          `json:"required,omitempty" yaml:"required,omitempty"`
	Items                *Schema           `json:"items,omitempty" yaml:"items,omitempty"`
	Ref                  string            `json:"$ref,omitempty" yaml:"$ref,omitempty"`
	AllOf                []Schema          `json:"allOf,omitempty" yaml:"allOf,omitempty"`
	OneOf                []Schema          `json:"oneOf,omitempty" yaml:"oneOf,omitempty"`
	AnyOf                []Schema          `json:"anyOf,omitempty" yaml:"anyOf,omitempty"`
	MinLength            *int              `json:"minLength,omitempty" yaml:"minLength,omitempty"`
	MaxLength            *int              `json:"maxLength,omitempty" yaml:"maxLength,omitempty"`
	Pattern              string            `json:"pattern,omitempty" yaml:"pattern,omitempty"`
	Enum                 []any             `json:"enum,omitempty" yaml:"enum,omitempty"`
	Default              any               `json:"default,omitempty" yaml:"default,omitempty"`
	Nullable             bool              `json:"nullable,omitempty" yaml:"nullable,omitempty"`
	ReadOnly             bool              `json:"readOnly,omitempty" yaml:"readOnly,omitempty"`
	WriteOnly            bool              `json:"writeOnly,omitempty" yaml:"writeOnly,omitempty"`
	Deprecated           bool              `json:"deprecated,omitempty" yaml:"deprecated,omitempty"`
	Minimum              *float64          `json:"minimum,omitempty" yaml:"minimum,omitempty"`
	Maximum              *float64          `json:"maximum,omitempty" yaml:"maximum,omitempty"`
	AdditionalProperties any               `json:"additionalProperties,omitempty" yaml:"additionalProperties,omitempty"`
}

type Components struct {
	Schemas         map[string]Schema         `json:"schemas,omitempty" yaml:"schemas,omitempty"`
	Responses       map[string]Response       `json:"responses,omitempty" yaml:"responses,omitempty"`
	Parameters      map[string]Parameter      `json:"parameters,omitempty" yaml:"parameters,omitempty"`
	RequestBodies   map[string]RequestBody    `json:"requestBodies,omitempty" yaml:"requestBodies,omitempty"`
	SecuritySchemes map[string]SecurityScheme `json:"securitySchemes,omitempty" yaml:"securitySchemes,omitempty"`
}

type SecurityScheme struct {
	Type         string                `json:"type" yaml:"type"`
	Description  string                `json:"description,omitempty" yaml:"description,omitempty"`
	Name         string                `json:"name,omitempty" yaml:"name,omitempty"`
	In           string                `json:"in,omitempty" yaml:"in,omitempty"`
	Scheme       string                `json:"scheme,omitempty" yaml:"scheme,omitempty"`
	BearerFormat string                `json:"bearerFormat,omitempty" yaml:"bearerFormat,omitempty"`
	Flows        map[string]OAuth2Flow `json:"flows,omitempty" yaml:"flows,omitempty"`
}

type OAuth2Flow struct {
	AuthorizationURL string            `json:"authorizationUrl,omitempty" yaml:"authorizationUrl,omitempty"`
	TokenURL         string            `json:"tokenUrl,omitempty" yaml:"tokenUrl,omitempty"`
	RefreshURL       string            `json:"refreshUrl,omitempty" yaml:"refreshUrl,omitempty"`
	Scopes           map[string]string `json:"scopes" yaml:"scopes"`
}

type Tag struct {
	Name        string `json:"name" yaml:"name"`
	Description string `json:"description" yaml:"description"`
}

// Parsed information structures
type RouteInfo struct {
	Method            string
	Path              string
	Handler           string
	Summary           string
	Description       string
	Parameters        []Parameter
	RequestBody       *RequestBody
	Responses         map[string]Response
	Tags              []string
	Security          []map[string][]string
	OperationID       string
	Deprecated        bool
	IsPublic          bool
	HasAuthMiddleware bool
}

type StructInfo struct {
	Name        string
	Description string
	Properties  map[string]Schema
	Required    []string
	Package     string
}

type FieldInfo struct {
	Name        string
	Type        string
	Description string
	Example     any
	Required    bool
	Validation  map[string]any
}

// HandlerMethodInfo holds file and method name for a handler
type HandlerMethodInfo struct {
	FilePath   string
	MethodName string
}

// TagInfo holds tag name and description
type TagInfo struct {
	Name        string
	Description string
}

// AnnotationInfo holds parsed OpenAPI annotation data from controller methods
type AnnotationInfo struct {
	Summary     string
	Description string
	Tags        []string
	Parameters  []Parameter
	RequestBody *RequestBody
	Responses   map[string]Response
	Router      RouterInfo
	Accept      []string
	Produce     []string
	Security    []map[string][]string
	Deprecated  bool
	OperationID string
	IsPublic    bool
	// ResponseExamples maps HTTP status code -> var/const name in the controller file
	ResponseExamples map[string]string
	// Scenarios holds multiple scenario definitions linking request and response examples
	Scenarios []ScenarioInfo
	// RequestExamples holds explicit @RequestExample annotations
	RequestExamples []RequestExampleInfo
	// ScenarioResponseExamples maps statusCode -> list of scenario responses
	ScenarioResponseExamples map[string][]ResponseExampleTarget
}

// ScenarioInfo holds a paired request payload example and response scenario
type ScenarioInfo struct {
	Name           string
	Summary        string
	RequestVar     string
	ResponseStatus string
	ResponseVar    string
}

// RequestExampleInfo holds a request payload example definition
type RequestExampleInfo struct {
	Name    string
	Summary string
	VarName string
}

// ResponseExampleTarget holds a scenario-specific response example
type ResponseExampleTarget struct {
	VarName      string
	ScenarioName string
	Summary      string
}

// RouterInfo holds parsed @Router annotation data
type RouterInfo struct {
	Path   string
	Method string
}

// QueryBuilderInfo holds information about querybuilder usage in a controller
type QueryBuilderInfo struct {
	UsesQueryBuilder bool
	AllowedFilters   []string
	AllowedSorts     []string
	AllowedIncludes  []string
	AllowedFields    []string
	HasPagination    bool
	PaginationType   string
	ModelType        string
}

// CollectTagsFromControllers scans all controller files and collects unique tags and their descriptions
func CollectTagsFromControllers(controllerDir string) []Tag {
	tagMap := make(map[string]string)
	_ = filepath.Walk(controllerDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(path, ".go") {
			fset := token.NewFileSet()
			node, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
			if err != nil {
				return nil
			}
			ast.Inspect(node, func(n ast.Node) bool {
				fn, ok := n.(*ast.FuncDecl)
				if !ok || fn.Doc == nil {
					return true
				}
				var tagName, tagDesc string
				for _, comment := range fn.Doc.List {
					text := comment.Text
					if strings.Contains(text, "@Tags") {
						re := regexp.MustCompile(`@Tags\s+([\w\-, &]+)`)
						if matches := re.FindStringSubmatch(text); len(matches) > 1 {
							tagName = strings.TrimSpace(strings.Split(matches[1], ",")[0])
						}
					}
					if strings.Contains(text, "@TagDescription") {
						re := regexp.MustCompile(`@TagDescription\s+(.+)`)
						if matches := re.FindStringSubmatch(text); len(matches) > 1 {
							tagDesc = strings.TrimSpace(matches[1])
						}
					}
				}
				if tagName != "" {
					if tagDesc != "" {
						tagMap[tagName] = tagDesc
					} else if _, exists := tagMap[tagName]; !exists {
						tagMap[tagName] = ""
					}
				}
				return true
			})
		}
		return nil
	})
	tags := make([]Tag, 0, len(tagMap))
	for name, desc := range tagMap {
		tags = append(tags, Tag{Name: name, Description: desc})
	}
	sort.Slice(tags, func(i, j int) bool {
		return tags[i].Name < tags[j].Name
	})
	return tags
}

// parseOpenAPIAnnotations extracts OpenAPI annotations from controller method comments
func parseOpenAPIAnnotations(controllerFile, methodName string) *AnnotationInfo {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, controllerFile, nil, parser.ParseComments)
	if err != nil {
		return nil
	}

	var annotation *AnnotationInfo
	ast.Inspect(node, func(n ast.Node) bool {
		if fn, ok := n.(*ast.FuncDecl); ok && fn.Name.Name == methodName {
			if fn.Doc != nil {
				annotation = parseAnnotationsFromComments(fn.Doc.List)
			}
			return false
		}
		return true
	})

	// Apply Scenarios into RequestBody and Responses
	if annotation != nil && len(annotation.Scenarios) > 0 {
		if annotation.RequestBody == nil {
			annotation.RequestBody = &RequestBody{
				Description: "Request body",
				Required:    true,
				Content:     make(map[string]MediaType),
			}
		}
		if annotation.RequestBody.Content == nil {
			annotation.RequestBody.Content = make(map[string]MediaType)
		}
		reqCT := "application/json"
		if len(annotation.Accept) > 0 {
			reqCT = annotation.Accept[0]
		}
		reqMT := annotation.RequestBody.Content[reqCT]
		if reqMT.Examples == nil {
			reqMT.Examples = make(map[string]ExampleObject)
		}

		for _, sc := range annotation.Scenarios {
			if sc.RequestVar != "" {
				reqVal := resolveExampleValue(node, sc.RequestVar)
				if reqVal != nil {
					summary := sc.Summary
					if summary == "" {
						summary = sc.Name
					}
					reqMT.Examples[sc.Name] = ExampleObject{
						Summary: summary,
						Value:   reqVal,
					}
					reqMT.Example = nil // mutually exclusive in OpenAPI 3.0
				}
			}

			if sc.ResponseStatus != "" && sc.ResponseVar != "" {
				respVal := resolveExampleValue(node, sc.ResponseVar)
				if respVal != nil {
					resp, ok := annotation.Responses[sc.ResponseStatus]
					if !ok {
						statusInt, _ := strconv.Atoi(sc.ResponseStatus)
						resp = Response{
							Description: http.StatusText(statusInt),
							Content:     make(map[string]MediaType),
						}
					}
					if resp.Content == nil {
						resp.Content = make(map[string]MediaType)
					}
					respCT := "application/json"
					if len(annotation.Produce) > 0 {
						respCT = annotation.Produce[0]
					}
					respMT := resp.Content[respCT]
					if respMT.Examples == nil {
						respMT.Examples = make(map[string]ExampleObject)
					}
					summary := sc.Summary
					if summary == "" {
						summary = sc.Name
					}
					respMT.Examples[sc.Name] = ExampleObject{
						Summary: summary,
						Value:   respVal,
					}
					respMT.Example = nil // mutually exclusive in OpenAPI 3.0
					resp.Content[respCT] = respMT
					annotation.Responses[sc.ResponseStatus] = resp
				}
			}
		}
		annotation.RequestBody.Content[reqCT] = reqMT
	}

	// Apply direct RequestExamples
	if annotation != nil && len(annotation.RequestExamples) > 0 {
		if annotation.RequestBody == nil {
			annotation.RequestBody = &RequestBody{
				Description: "Request body",
				Required:    true,
				Content:     make(map[string]MediaType),
			}
		}
		if annotation.RequestBody.Content == nil {
			annotation.RequestBody.Content = make(map[string]MediaType)
		}
		reqCT := "application/json"
		if len(annotation.Accept) > 0 {
			reqCT = annotation.Accept[0]
		}
		reqMT := annotation.RequestBody.Content[reqCT]
		if reqMT.Examples == nil {
			reqMT.Examples = make(map[string]ExampleObject)
		}
		for _, rx := range annotation.RequestExamples {
			reqVal := resolveExampleValue(node, rx.VarName)
			if reqVal != nil {
				if rx.Name == "default" && len(annotation.RequestExamples) == 1 && len(reqMT.Examples) == 0 {
					reqMT.Example = reqVal
				} else {
					reqMT.Examples[rx.Name] = ExampleObject{
						Summary: rx.Summary,
						Value:   reqVal,
					}
					reqMT.Example = nil
				}
			}
		}
		annotation.RequestBody.Content[reqCT] = reqMT
	}

	// Apply ScenarioResponseExamples (e.g. @ResponseExample 201:full_data "summary" ExampleVar)
	if annotation != nil && len(annotation.ScenarioResponseExamples) > 0 {
		for statusCode, targets := range annotation.ScenarioResponseExamples {
			for _, target := range targets {
				val := resolveExampleValue(node, target.VarName)
				if val != nil {
					resp, ok := annotation.Responses[statusCode]
					if !ok {
						statusInt, _ := strconv.Atoi(statusCode)
						resp = Response{
							Description: http.StatusText(statusInt),
							Content:     make(map[string]MediaType),
						}
					}
					if resp.Content == nil {
						resp.Content = make(map[string]MediaType)
					}
					respCT := "application/json"
					if len(annotation.Produce) > 0 {
						respCT = annotation.Produce[0]
					}
					respMT := resp.Content[respCT]
					if respMT.Examples == nil {
						respMT.Examples = make(map[string]ExampleObject)
					}
					respMT.Examples[target.ScenarioName] = ExampleObject{
						Summary: target.Summary,
						Value:   val,
					}
					respMT.Example = nil
					resp.Content[respCT] = respMT
					annotation.Responses[statusCode] = resp
				}
			}
		}
	}

	// Resolve @ResponseExample var/const names to their values (from same file or external example map)
	if annotation != nil && len(annotation.ResponseExamples) > 0 {
		for statusCode, varName := range annotation.ResponseExamples {
			exampleVal := resolveExampleValue(node, varName)
			if exampleVal == nil {
				continue
			}
			// Inject example into every media type of the matching response
			resp, ok := annotation.Responses[statusCode]
			if !ok {
				statusInt, _ := strconv.Atoi(statusCode)
				resp = Response{
					Description: http.StatusText(statusInt),
					Content:     make(map[string]MediaType),
				}
			}
			if resp.Content == nil {
				resp.Content = make(map[string]MediaType)
			}
			if len(resp.Content) == 0 {
				resp.Content["application/json"] = MediaType{Example: exampleVal}
			} else {
				newContent := make(map[string]MediaType, len(resp.Content))
				for ct, mt := range resp.Content {
					if len(mt.Examples) == 0 {
						mt.Example = exampleVal
					}
					newContent[ct] = mt
				}
				resp.Content = newContent
			}
			annotation.Responses[statusCode] = resp
		}
	}

	return annotation
}

// resolveExampleValue looks up an example value by name from the local file AST or globalExampleMap
func resolveExampleValue(node *ast.File, varName string) any {
	exampleVal := extractVarValueFromFile(node, varName)
	if exampleVal == nil && globalExampleMap != nil {
		if val, ok := globalExampleMap[varName]; ok {
			exampleVal = val
		} else if dotIdx := strings.LastIndex(varName, "."); dotIdx != -1 {
			if val, ok := globalExampleMap[varName[dotIdx+1:]]; ok {
				exampleVal = val
			}
		}
	}
	return exampleVal
}

// extractVarValueFromFile looks up a package-level var or const declaration by name
// in an already-parsed AST node and returns its value as a Go interface{}.
// Supported literal kinds: string, int, float, bool, composite literals (encoded as JSON).
func extractVarValueFromFile(node *ast.File, varName string) any {
	for _, decl := range node.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		if genDecl.Tok != token.VAR && genDecl.Tok != token.CONST {
			continue
		}
		for _, spec := range genDecl.Specs {
			valSpec, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range valSpec.Names {
				if name.Name != varName {
					continue
				}
				if i >= len(valSpec.Values) {
					continue
				}
				return evalExprToInterface(valSpec.Values[i])
			}
		}
	}
	return nil
}

// evalExprToInterface converts a simple AST expression to a Go interface{} value.
// Handles basic literals, unary minus, composite literals (struct/map/slice), and identifiers (true/false/nil).
func evalExprToInterface(expr ast.Expr) any {
	switch e := expr.(type) {
	case *ast.BasicLit:
		switch e.Kind {
		case token.STRING:
			v, err := strconv.Unquote(e.Value)
			if err != nil {
				return e.Value
			}
			// If the string is valid JSON, return it as a decoded value so the
			// OpenAPI output keeps it as a structured object instead of a plain string.
			var decoded any
			if json.Unmarshal([]byte(v), &decoded) == nil {
				return decoded
			}
			return v
		case token.INT:
			if v, err := strconv.ParseInt(e.Value, 0, 64); err == nil {
				return v
			}
			return e.Value
		case token.FLOAT:
			if v, err := strconv.ParseFloat(e.Value, 64); err == nil {
				return v
			}
			return e.Value
		}
	case *ast.UnaryExpr:
		// Handle negation: -42, -3.14
		if e.Op == token.SUB {
			inner := evalExprToInterface(e.X)
			switch v := inner.(type) {
			case int64:
				return -v
			case float64:
				return -v
			}
		}
	case *ast.Ident:
		switch e.Name {
		case "true":
			return true
		case "false":
			return false
		case "nil":
			return nil
		}
	case *ast.CompositeLit:
		// Map or slice/array literal
		if _, isMap := e.Type.(*ast.MapType); isMap {
			m := make(map[string]any)
			for _, elt := range e.Elts {
				if kv, ok := elt.(*ast.KeyValueExpr); ok {
					key := ""
					switch k := kv.Key.(type) {
					case *ast.BasicLit:
						key, _ = strconv.Unquote(k.Value)
					case *ast.Ident:
						key = k.Name
					}
					if key != "" {
						m[key] = evalExprToInterface(kv.Value)
					}
				}
			}
			return m
		}
		// Struct or slice literal - try to represent as a map (key=field, val=value)
		hasKeyValue := len(e.Elts) > 0
		if hasKeyValue {
			_, firstIsKV := e.Elts[0].(*ast.KeyValueExpr)
			if firstIsKV {
				// Struct literal with named fields
				m := make(map[string]any)
				for _, elt := range e.Elts {
					if kv, ok := elt.(*ast.KeyValueExpr); ok {
						key := ""
						if ident, ok := kv.Key.(*ast.Ident); ok {
							key = ident.Name
						}
						if key != "" {
							m[key] = evalExprToInterface(kv.Value)
						}
					}
				}
				return m
			}
		}
		// Slice/array literal without named fields
		var arr []any
		for _, elt := range e.Elts {
			arr = append(arr, evalExprToInterface(elt))
		}
		return arr
	}
	return nil
}

// parseAnnotationsFromComments parses OpenAPI annotations from comment lines
func parseAnnotationsFromComments(comments []*ast.Comment) *AnnotationInfo {
	annotation := &AnnotationInfo{
		Parameters:               []Parameter{},
		Responses:                make(map[string]Response),
		Accept:                   []string{},
		Produce:                  []string{},
		Security:                 []map[string][]string{},
		ResponseExamples:         make(map[string]string),
		Scenarios:                []ScenarioInfo{},
		RequestExamples:          []RequestExampleInfo{},
		ScenarioResponseExamples: make(map[string][]ResponseExampleTarget),
	}

	var fullComment strings.Builder
	for _, comment := range comments {
		fullComment.WriteString(comment.Text + "\n")
	}

	// Parse @Summary
	if re := regexp.MustCompile(`@Summary\s+(.+)`); re.MatchString(fullComment.String()) {
		if matches := re.FindStringSubmatch(fullComment.String()); len(matches) > 1 {
			annotation.Summary = strings.TrimSpace(matches[1])
		}
	}

	// Parse @Description (can be multi-line)
	if re := regexp.MustCompile(`@Description\s+([\s\S]*?)(?:@\w+|$)`); re.MatchString(fullComment.String()) {
		if matches := re.FindStringSubmatch(fullComment.String()); len(matches) > 1 {
			desc := strings.TrimSpace(matches[1])
			desc = strings.ReplaceAll(desc, "//", "")
			desc = strings.TrimSpace(desc)
			annotation.Description = desc
		}
	}

	// Parse @Tags
	if re := regexp.MustCompile(`@Tags\s+([\w\-, &]+)`); re.MatchString(fullComment.String()) {
		if matches := re.FindStringSubmatch(fullComment.String()); len(matches) > 1 {
			tags := strings.Split(strings.TrimSpace(matches[1]), ",")
			for i := range tags {
				tags[i] = strings.TrimSpace(tags[i])
			}
			annotation.Tags = tags
		}
	}

	// Parse @Accept (also supports @Consumes)
	acceptRe := regexp.MustCompile(`@(?:Accept|Consumes)\s+([\w\-, /]+)`)
	if acceptRe.MatchString(fullComment.String()) {
		if matches := acceptRe.FindStringSubmatch(fullComment.String()); len(matches) > 1 {
			accepts := strings.Split(strings.TrimSpace(matches[1]), ",")
			for i := range accepts {
				accepts[i] = strings.TrimSpace(accepts[i])
				switch accepts[i] {
				case "json":
					accepts[i] = "application/json"
				case "xml":
					accepts[i] = "application/xml"
				case "form":
					accepts[i] = "application/x-www-form-urlencoded"
				case "multipart":
					accepts[i] = "multipart/form-data"
				}
			}
			annotation.Accept = accepts
		}
	}

	// Parse @Produce
	if re := regexp.MustCompile(`@Produce\s+([\w\-, /]+)`); re.MatchString(fullComment.String()) {
		if matches := re.FindStringSubmatch(fullComment.String()); len(matches) > 1 {
			produces := strings.Split(strings.TrimSpace(matches[1]), ",")
			for i := range produces {
				produces[i] = strings.TrimSpace(produces[i])
				switch produces[i] {
				case "json":
					produces[i] = "application/json"
				case "xml":
					produces[i] = "application/xml"
				case "html":
					produces[i] = "text/html"
				case "plain":
					produces[i] = "text/plain"
				}
			}
			annotation.Produce = produces
		}
	}

	// Parse @Security
	securityRe := regexp.MustCompile(`@Security\s+(\w+)(?:\s+\[([^\]]*)\])?`)
	securityMatches := securityRe.FindAllStringSubmatch(fullComment.String(), -1)
	for _, match := range securityMatches {
		if len(match) >= 2 {
			securityScheme := strings.TrimSpace(match[1])
			var scopes []string
			if len(match) > 2 && match[2] != "" {
				scopes = strings.Split(strings.TrimSpace(match[2]), ",")
				for i := range scopes {
					scopes[i] = strings.TrimSpace(scopes[i])
				}
			}
			annotation.Security = append(annotation.Security, map[string][]string{
				securityScheme: scopes,
			})
		}
	}

	// Parse @Deprecated
	if strings.Contains(fullComment.String(), "@Deprecated") || strings.Contains(fullComment.String(), "@deprecated") {
		annotation.Deprecated = true
	}

	// Parse @Public (marks endpoint as not requiring authentication)
	if strings.Contains(fullComment.String(), "@Public") || strings.Contains(fullComment.String(), "@public") {
		annotation.IsPublic = true
	}

	// Parse @ID (operationId)
	if re := regexp.MustCompile(`@ID\s+(\w+)`); re.MatchString(fullComment.String()) {
		if matches := re.FindStringSubmatch(fullComment.String()); len(matches) > 1 {
			annotation.OperationID = strings.TrimSpace(matches[1])
		}
	}

	// Parse @Scenario <name> "<summary>" <requestVar> <statusCode> <responseVar>
	scenarioWithSummaryRe := regexp.MustCompile(`@Scenario\s+([a-zA-Z0-9_\-]+)\s+"([^"]*)"\s+([a-zA-Z0-9_\.\-]+)\s+(\d{3})\s+([a-zA-Z0-9_\.\-]+)`)
	for _, match := range scenarioWithSummaryRe.FindAllStringSubmatch(fullComment.String(), -1) {
		if len(match) >= 6 {
			annotation.Scenarios = append(annotation.Scenarios, ScenarioInfo{
				Name:           strings.TrimSpace(match[1]),
				Summary:        strings.TrimSpace(match[2]),
				RequestVar:     strings.TrimSpace(match[3]),
				ResponseStatus: strings.TrimSpace(match[4]),
				ResponseVar:    strings.TrimSpace(match[5]),
			})
		}
	}
	// Fallback for @Scenario without quoted summary: @Scenario <name> <requestVar> <statusCode> <responseVar>
	scenarioNoSummaryRe := regexp.MustCompile(`@Scenario\s+([a-zA-Z0-9_\-]+)\s+([a-zA-Z0-9_\.\-]+)\s+(\d{3})\s+([a-zA-Z0-9_\.\-]+)`)
	for _, match := range scenarioNoSummaryRe.FindAllStringSubmatch(fullComment.String(), -1) {
		name := strings.TrimSpace(match[1])
		alreadyCaptured := false
		for _, sc := range annotation.Scenarios {
			if sc.Name == name {
				alreadyCaptured = true
				break
			}
		}
		if !alreadyCaptured && len(match) >= 5 {
			annotation.Scenarios = append(annotation.Scenarios, ScenarioInfo{
				Name:           name,
				Summary:        name,
				RequestVar:     strings.TrimSpace(match[2]),
				ResponseStatus: strings.TrimSpace(match[3]),
				ResponseVar:    strings.TrimSpace(match[4]),
			})
		}
	}

	// Parse @RequestExample [name] ["summary"] <varName>
	reqExWithSummaryRe := regexp.MustCompile(`@RequestExample\s+([a-zA-Z0-9_\-]+)\s+"([^"]*)"\s+([a-zA-Z0-9_\.\-]+)`)
	for _, match := range reqExWithSummaryRe.FindAllStringSubmatch(fullComment.String(), -1) {
		if len(match) >= 4 {
			annotation.RequestExamples = append(annotation.RequestExamples, RequestExampleInfo{
				Name:    strings.TrimSpace(match[1]),
				Summary: strings.TrimSpace(match[2]),
				VarName: strings.TrimSpace(match[3]),
			})
		}
	}
	reqExSingleRe := regexp.MustCompile(`@RequestExample\s+([a-zA-Z0-9_\.\-]+)`)
	for _, match := range reqExSingleRe.FindAllStringSubmatch(fullComment.String(), -1) {
		v := strings.TrimSpace(match[1])
		if len(annotation.RequestExamples) == 0 {
			annotation.RequestExamples = append(annotation.RequestExamples, RequestExampleInfo{
				Name:    "default",
				Summary: "Default Request",
				VarName: v,
			})
		}
	}

	// Parse @ResponseExample <statusCode>:<scenarioName> ["summary"] <varName>
	respExScenarioRe := regexp.MustCompile(`@ResponseExample\s+(\d+):([a-zA-Z0-9_\-]+)(?:\s+"([^"]*)")?\s+([a-zA-Z0-9_\.\-]+)`)
	for _, match := range respExScenarioRe.FindAllStringSubmatch(fullComment.String(), -1) {
		if len(match) >= 5 {
			statusCode := strings.TrimSpace(match[1])
			scenarioName := strings.TrimSpace(match[2])
			summary := strings.TrimSpace(match[3])
			varName := strings.TrimSpace(match[4])
			if summary == "" {
				summary = scenarioName
			}
			annotation.ScenarioResponseExamples[statusCode] = append(annotation.ScenarioResponseExamples[statusCode], ResponseExampleTarget{
				VarName:      varName,
				ScenarioName: scenarioName,
				Summary:      summary,
			})
		}
	}

	// Parse standard @ResponseExample <statusCode> <varName>
	// Example: // @ResponseExample 200 MyExampleVar or // @ResponseExample 200 examples.MyExampleVar
	responseExampleRe := regexp.MustCompile(`@ResponseExample\s+(\d+)\s+([a-zA-Z0-9_\.\-]+)`)
	for _, match := range responseExampleRe.FindAllStringSubmatch(fullComment.String(), -1) {
		if len(match) >= 3 {
			statusCode := strings.TrimSpace(match[1])
			varName := strings.TrimSpace(match[2])
			annotation.ResponseExamples[statusCode] = varName
		}
	}

	// Parse @Router
	if re := regexp.MustCompile(`@Router\s+([^\s]+)\s+\[(\w+)\]`); re.MatchString(fullComment.String()) {
		if matches := re.FindStringSubmatch(fullComment.String()); len(matches) > 2 {
			annotation.Router = RouterInfo{
				Path:   strings.TrimSpace(matches[1]),
				Method: strings.ToUpper(strings.TrimSpace(matches[2])),
			}
		}
	}

	// Parse @Param annotations with enhanced support
	paramRe := regexp.MustCompile(`@Param\s+(\w+)\s+(\w+)\s+(\S+)\s+(true|false)\s+"([^"]*)"(?:\s+(.+))?`)
	paramMatches := paramRe.FindAllStringSubmatch(fullComment.String(), -1)
	for _, match := range paramMatches {
		if len(match) >= 6 {
			param := Parameter{
				Name:        match[1],
				In:          match[2],
				Description: match[5],
				Required:    match[4] == "true",
				Schema:      schemaFromAnnotationType(match[3]),
			}
			if param.In == "path" {
				param.Required = true
			}

			// Parse additional schema properties from the optional part
			if len(match) > 6 && match[6] != "" {
				parseParameterExtras(&param, match[6])
			}

			annotation.Parameters = append(annotation.Parameters, param)
		}
	}

	// Parse @Success and @Failure annotations with enhanced support.
	//
	// Supported syntaxes:
	//   @Success 200 {object}  responses.Foo              "Description"
	//   @Success 200 {array}   responses.Foo              "Description"
	//   @Success 200 {oneOf}   responses.Foo|responses.Bar "Description"  <- oneOf composition
	//   @Success 200 {anyOf}   responses.Foo|responses.Bar "Description"  <- anyOf composition
	//   @Success 200 {object}  responses.Foo|responses.Bar "Description"  <- pipe triggers oneOf
	//
	// Multiple lines with the same status code are automatically merged with oneOf.

	// compositionKeyword maps the braced keyword to the merge strategy used when
	// multiple schemas are collected for a single status code.
	type responseEntry struct {
		statusCode  string
		description string
		composition string // "oneOf", "anyOf", "allOf", or "" (single)
		schemas     []Schema
	}

	// responseRe matches the full annotation line and captures:
	//   [1] keyword  (Success|Failure)
	//   [2] status   (\d+)
	//   [3] wrapper  (object|array|string|integer|number|boolean|oneOf|anyOf|allOf)
	//   [4] types    (one or more pipe-separated type names)
	//   [5] description (optional quoted string)
	responseRe := regexp.MustCompile(
		`@(Success|Failure)\s+(\d+)\s+\{(object|array|string|integer|number|boolean|oneOf|anyOf|allOf)\}\s+(\S+)\s*(?:"([^"]*)")?`,
	)

	// ordered list of entries so we can deterministically merge them
	var responseEntries []responseEntry

	responseMatches := responseRe.FindAllStringSubmatch(fullComment.String(), -1)
	for _, match := range responseMatches {
		if len(match) < 5 {
			continue
		}
		statusCode := match[2]
		wrapper := match[3]       // object|array|string|integer|number|boolean|oneOf|anyOf|allOf
		declaredTypes := match[4] // may contain | for multiple types
		description := "Success"
		if match[1] == "Failure" {
			description = "Error"
		}
		if len(match) > 5 && match[5] != "" {
			description = match[5]
		}

		// Split pipe-separated types into individual schemas
		typeList := strings.Split(declaredTypes, "|")
		var schemas []Schema
		for _, rawType := range typeList {
			rawType = strings.TrimSpace(rawType)
			if rawType == "" {
				continue
			}
			s := schemaFromAnnotationType(rawType)
			// Apply primitive wrapper overrides (only for single-type, non-composition wrappers)
			switch wrapper {
			case "array":
				if s.Type != "array" {
					item := s
					s = Schema{Type: "array", Items: &item}
				}
			case "string", "integer", "number", "boolean":
				s = Schema{Type: wrapper}
			}
			schemas = append(schemas, s)
		}

		if len(schemas) == 0 {
			continue
		}

		// Determine the composition keyword for this annotation line
		composition := ""
		switch wrapper {
		case "oneOf":
			composition = "oneOf"
		case "anyOf":
			composition = "anyOf"
		case "allOf":
			composition = "allOf"
		default:
			if len(schemas) > 1 {
				// Multiple schemas specified via pipes without explicit keyword -> oneOf
				composition = "oneOf"
			}
		}

		responseEntries = append(responseEntries, responseEntry{
			statusCode:  statusCode,
			description: description,
			composition: composition,
			schemas:     schemas,
		})
	}

	// Group entries by status code (preserving insertion order for determinism)
	type groupKey = string
	groupOrder := make([]groupKey, 0)
	groupMap := make(map[groupKey][]responseEntry)
	for _, entry := range responseEntries {
		if _, exists := groupMap[entry.statusCode]; !exists {
			groupOrder = append(groupOrder, entry.statusCode)
		}
		groupMap[entry.statusCode] = append(groupMap[entry.statusCode], entry)
	}

	contentTypes := annotation.Produce
	if len(contentTypes) == 0 {
		contentTypes = []string{"application/json"}
	}

	for _, statusCode := range groupOrder {
		entries := groupMap[statusCode]

		// Collect all schemas across all lines for this status code
		var allSchemas []Schema
		var mergeComposition string // the composition keyword to use when merging across lines
		description := entries[0].description
		for _, e := range entries {
			allSchemas = append(allSchemas, e.schemas...)
			// If any line has a composition keyword, propagate it
			if e.composition != "" && mergeComposition == "" {
				mergeComposition = e.composition
			}
		}

		// Build the final response schema
		var responseSchema Schema
		switch {
		case len(allSchemas) == 1 && mergeComposition == "":
			// Simple single schema – no composition wrapper needed
			responseSchema = allSchemas[0]
		case mergeComposition == "anyOf":
			responseSchema = Schema{AnyOf: allSchemas}
		case mergeComposition == "allOf":
			responseSchema = Schema{AllOf: allSchemas}
		default:
			// oneOf is the default for multiple schemas (whether from pipes or multiple lines)
			responseSchema = Schema{OneOf: allSchemas}
		}

		content := make(map[string]MediaType, len(contentTypes))
		for _, ct := range contentTypes {
			content[ct] = MediaType{Schema: responseSchema}
		}
		annotation.Responses[statusCode] = Response{
			Description: description,
			Content:     content,
		}
	}

	// Parse request body from @Param with body type
	for _, param := range annotation.Parameters {
		if param.In == "body" {
			contentType := "application/json"
			if len(annotation.Accept) > 0 {
				contentType = annotation.Accept[0]
			}

			annotation.RequestBody = &RequestBody{
				Description: param.Description,
				Required:    param.Required,
				Content: map[string]MediaType{
					contentType: {
						Schema: param.Schema,
					},
				},
			}
			break
		}
	}

	// Remove body parameters from the parameters list since they're now in RequestBody
	filteredParams := []Parameter{}
	for _, param := range annotation.Parameters {
		if param.In != "body" {
			filteredParams = append(filteredParams, param)
		}
	}
	annotation.Parameters = filteredParams

	return annotation
}

func schemaFromAnnotationType(declaredType string) Schema {
	declaredType = strings.TrimSpace(declaredType)
	declaredType = strings.TrimPrefix(declaredType, "*")

	if after, ok := strings.CutPrefix(declaredType, "[]"); ok {
		itemSchema := schemaFromAnnotationType(after)
		return Schema{Type: "array", Items: &itemSchema}
	}

	if strings.HasPrefix(declaredType, "map[") ||
		strings.HasPrefix(declaredType, "object{") ||
		declaredType == "object" || declaredType == "any" || declaredType == "interface{}" {
		return Schema{Type: "object"}
	}
	if index := strings.Index(declaredType, "{"); index >= 0 {
		declaredType = declaredType[:index]
	}
	if strings.HasSuffix(declaredType, ".Json") || declaredType == "Json" {
		return Schema{Type: "object"}
	}

	switch declaredType {
	case "string":
		return Schema{Type: "string"}
	case "file":
		return Schema{Type: "string", Format: "binary"}
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "integer":
		return Schema{Type: "integer"}
	case "float32", "float64", "number":
		return Schema{Type: "number"}
	case "bool", "boolean":
		return Schema{Type: "boolean"}
	case "time.Time", "Time":
		return Schema{Type: "string", Format: "date-time"}
	}

	// Generic response annotations such as responses.APIResponse{data=models.User}
	// currently map to their concrete envelope component.
	if strings.Contains(declaredType, ".") {
		parts := strings.Split(declaredType, ".")
		declaredType = parts[len(parts)-1]
	}

	return Schema{Ref: "#/components/schemas/" + declaredType}
}

// parseParameterExtras parses additional parameter properties like Enums, default, minimum, maximum
func parseParameterExtras(param *Parameter, extras string) {
	// Parse Enums
	if re := regexp.MustCompile(`Enums\(([^)]+)\)`); re.MatchString(extras) {
		if matches := re.FindStringSubmatch(extras); len(matches) > 1 {
			enumValues := strings.Split(matches[1], ",")
			param.Schema.Enum = make([]any, len(enumValues))
			for i, val := range enumValues {
				param.Schema.Enum[i] = strings.TrimSpace(val)
			}
		}
	}

	// Parse default
	if re := regexp.MustCompile(`default\(([^)]+)\)`); re.MatchString(extras) {
		if matches := re.FindStringSubmatch(extras); len(matches) > 1 {
			defaultVal := strings.TrimSpace(matches[1])
			// Remove quotes if present
			defaultVal = strings.Trim(defaultVal, `"'`)
			switch param.Schema.Type {
			case "integer":
				if intVal, err := strconv.Atoi(defaultVal); err == nil {
					param.Schema.Default = intVal
				}
			case "number":
				if floatVal, err := strconv.ParseFloat(defaultVal, 64); err == nil {
					param.Schema.Default = floatVal
				}
			case "boolean":
				param.Schema.Default = defaultVal == "true"
			default:
				param.Schema.Default = defaultVal
			}
		}
	}

	// Parse minimum
	if re := regexp.MustCompile(`minimum\(([^)]+)\)`); re.MatchString(extras) {
		if matches := re.FindStringSubmatch(extras); len(matches) > 1 {
			if minVal, err := strconv.ParseFloat(strings.TrimSpace(matches[1]), 64); err == nil {
				param.Schema.Minimum = &minVal
			}
		}
	}

	// Parse maximum
	if re := regexp.MustCompile(`maximum\(([^)]+)\)`); re.MatchString(extras) {
		if matches := re.FindStringSubmatch(extras); len(matches) > 1 {
			if maxVal, err := strconv.ParseFloat(strings.TrimSpace(matches[1]), 64); err == nil {
				param.Schema.Maximum = &maxVal
			}
		}
	}

	// Parse example
	if re := regexp.MustCompile(`example\(([^)]+)\)`); re.MatchString(extras) {
		if matches := re.FindStringSubmatch(extras); len(matches) > 1 {
			exampleVal := strings.TrimSpace(matches[1])
			exampleVal = strings.Trim(exampleVal, `"'`)
			switch param.Schema.Type {
			case "integer":
				if intVal, err := strconv.Atoi(exampleVal); err == nil {
					param.Schema.Example = intVal
				}
			case "number":
				if floatVal, err := strconv.ParseFloat(exampleVal, 64); err == nil {
					param.Schema.Example = floatVal
				}
			case "boolean":
				param.Schema.Example = exampleVal == "true"
			default:
				param.Schema.Example = exampleVal
			}
		}
	}

	// Parse format for specific types
	if param.Schema.Type == "string" {
		if strings.Contains(extras, "format(date-time)") {
			param.Schema.Format = "date-time"
		} else if strings.Contains(extras, "format(date)") {
			param.Schema.Format = "date"
		} else if strings.Contains(extras, "format(email)") {
			param.Schema.Format = "email"
		} else if strings.Contains(extras, "format(uri)") {
			param.Schema.Format = "uri"
		} else if strings.Contains(extras, "format(ulid)") {
			param.Schema.Format = "ulid"
		} else if strings.Contains(extras, "format(uuid)") {
			param.Schema.Format = "uuid"
		} else if strings.Contains(extras, "format(password)") {
			param.Schema.Format = "password"
		} else if strings.Contains(extras, "format(binary)") {
			param.Schema.Format = "binary"
		} else if strings.Contains(extras, "format(byte)") {
			param.Schema.Format = "byte"
		}
	}

	// Parse collectionFormat for array parameters
	if param.Schema.Type == "array" || strings.Contains(extras, "collectionFormat") {
		if strings.Contains(extras, "collectionFormat(csv)") {
			// CSV is the default, no need to set anything special
		} else if strings.Contains(extras, "collectionFormat(ssv)") {
			// Space separated values
		} else if strings.Contains(extras, "collectionFormat(tsv)") {
			// Tab separated values
		} else if strings.Contains(extras, "collectionFormat(pipes)") {
			// Pipe separated values
		} else if strings.Contains(extras, "collectionFormat(multi)") {
			// Multiple parameter instances
		}
	}
}

func (r *GenerateOpenApi) Generate() error {
	log.Println("Starting OpenAPI 3.0 specification generation...")

	// Build the handler map once
	log.Println("Building handler method map from controllers...")
	globalHandlerMap = BuildHandlerMethodMap("app/http/controllers")

	// Build request and response examples map from app and modules/**/http/{requests,responses}/examples
	log.Println("Building examples map from app and modules...")
	globalExampleMap = loadExampleMaps("app", "modules")
	log.Printf("Loaded %d total example entries from app and modules", len(globalExampleMap))

	// Build variable-to-type map from routes directory
	log.Println("Building variable-to-type map from routes directory...")
	varTypeMap = buildVarTypeMapFromDirectory("routes")

	// Collect tags dynamically
	log.Println("Collecting tags dynamically from controllers...")
	dynamicTags := CollectTagsFromControllers("app/http/controllers")

	port := r.getString("http.port", "7600")
	outputYAML := r.getString("openapi.output_yaml", "public/docs/openapi.yaml")
	outputJSON := r.getString("openapi.output_json", "public/docs/openapi.json")

	// Initialize OpenAPI specification
	log.Println("Initializing OpenAPI specification structure...")
	openAPI := &OpenAPI{
		OpenAPI: "3.0.3",
		Info: Info{
			Title:       r.getString("openapi.title", "Goravel API"),
			Description: r.getString("openapi.description", "Multi-organization API with role-based access control and activity logging"),
			Version:     r.getString("openapi.version", "1.0.0"),
			Contact: Contact{
				Name:  r.getString("openapi.contact.name", "Goravel Team"),
				Email: r.getString("openapi.contact.email", "support@goravel.com"),
				URL:   r.getString("openapi.contact.url", "https://goravel.com"),
			},
		},
		Servers: []Server{
			{
				URL:         fmt.Sprintf("http://localhost:%s", port),
				Description: "Development server",
			},
			{
				URL:         r.getString("openapi.production_url", "https://api.goravel.com"),
				Description: "Production server",
			},
		},
		Paths:      make(map[string]PathItem),
		Components: Components{Schemas: make(map[string]Schema)},
		Security: []map[string][]string{
			{"BearerAuth": {}},
		},
		Tags: dynamicTags,
	}

	// Parse routes from routes directory
	log.Println("Parsing routes from API routes directory...")
	routes := parseRoutesFromDirectory("routes")
	log.Printf("Found %d routes to process", len(routes))

	// Parse models from model files and auth package
	log.Println("Parsing models from model directory and auth package...")
	models := parseModelsFromDirectory("app/models")
	if authDirOut, err := exec.Command("go", "list", "-f", "{{.Dir}}", "github.com/rusmanplatd/goravel-supabase/auth").Output(); err == nil {
		if authDir := strings.TrimSpace(string(authDirOut)); authDir != "" {
			authModels := parseModelsFromDirectory(authDir)
			maps.Copy(models, authModels)
		}
	}
	log.Printf("Found %d models to process", len(models))

	// Parse request schemas
	log.Println("Parsing request schemas from requests directory...")
	requests := parseRequestSchemas("app/http/requests")
	log.Printf("Found %d request schemas to process", len(requests))

	// Parse response schemas
	log.Println("Parsing response schemas from responses directory...")
	responses := parseResponseSchemas("app/http/responses")
	log.Printf("Found %d response schemas to process", len(responses))

	// Build OpenAPI paths from routes
	log.Println("Building OpenAPI paths from parsed routes...")
	buildPaths(openAPI, routes)

	// Ensure all used tags are present in openAPI.Tags
	usedTags := make(map[string]bool)
	for _, pathItem := range openAPI.Paths {
		for _, op := range operationsInPathItem(pathItem) {
			if op != nil {
				for _, tag := range op.Tags {
					usedTags[tag] = true
				}
			}
		}
	}
	existingTags := make(map[string]bool)
	for _, tag := range openAPI.Tags {
		existingTags[tag.Name] = true
	}
	for tag := range usedTags {
		if !existingTags[tag] {
			openAPI.Tags = append(openAPI.Tags, Tag{Name: tag, Description: ""})
		}
	}
	sort.Slice(openAPI.Tags, func(i, j int) bool {
		return openAPI.Tags[i].Name < openAPI.Tags[j].Name
	})

	// Add schemas to components
	log.Println("Adding schemas to OpenAPI components...")
	addSchemas(openAPI, models, requests, responses)

	// Ensure all referenced schemas exist to avoid invalid refs breaking UI
	log.Println("Ensuring all referenced schemas exist...")
	ensureReferencedSchemasExist(openAPI)

	// Add security schemes
	log.Println("Adding security schemes to OpenAPI specification...")
	addSecuritySchemes(openAPI)

	if err := validateOpenAPI(openAPI); err != nil {
		return fmt.Errorf("validate generated OpenAPI document: %w", err)
	}

	// Generate YAML file
	log.Println("Generating YAML specification file...")
	if err := generateYAML(openAPI, outputYAML); err != nil {
		return err
	}

	// Generate JSON file
	log.Println("Generating JSON specification file...")
	if err := generateJSON(openAPI, outputJSON); err != nil {
		return err
	}

	log.Println("OpenAPI 3.0 specification generated successfully!")
	log.Println("Generated files:")
	log.Printf("  - YAML: %s", outputYAML)
	log.Printf("  - JSON: %s", outputJSON)

	return nil
}

func (r *GenerateOpenApi) Handle(ctx console.Context) error {
	ctx.Info("Generating OpenAPI 3.0 documentation...")
	ctx.Info("Running OpenAPI 3.0 generator...")

	if err := r.Generate(); err != nil {
		return err
	}

	ctx.Info("Generated specification passed structural validation.")
	ctx.Info("OpenAPI 3.0 documentation generated successfully!")
	ctx.Info("You can view the API documentation at:")
	port := r.getString("http.port", "7600")
	ctx.Info(fmt.Sprintf("- OpenAPI 3.0 UI (Swagger): http://localhost:%s/api/docs/openapi.html", port))
	ctx.Info(fmt.Sprintf("- OpenAPI 3.0 UI (Scalar):  http://localhost:%s/api/docs/scalar.html", port))
	ctx.Info(fmt.Sprintf("- OpenAPI 3.0 YAML:         http://localhost:%s/api/docs/openapi.yaml", port))
	ctx.Info(fmt.Sprintf("- OpenAPI 3.0 JSON:         http://localhost:%s/api/docs/openapi.json", port))

	return nil
}

func parseRoutesFromDirectory(dir string) []RouteInfo {
	var allRoutes []RouteInfo

	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.HasSuffix(path, ".go") {
			routes := parseRoutesFromFile(path)
			allRoutes = append(allRoutes, routes...)
		}
		return nil
	})

	return allRoutes
}

func parseRoutesFromFile(filename string) []RouteInfo {
	var routes []RouteInfo

	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	if err != nil {
		log.Printf("Error parsing routes file: %v\n", err)
		return routes
	}

	// Extract route information from the AST
	ast.Inspect(node, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			route := extractRouteFromCall(call, fset)
			if route.Path != "" {
				routes = append(routes, route)
			}
		}
		return true
	})

	return routes
}

// extractRouteFromCall now uses dynamic annotation parsing instead of hardcoded mappings
func extractRouteFromCall(call *ast.CallExpr, fset *token.FileSet) RouteInfo {
	route := RouteInfo{}

	// Check if this is a method call (e.g., Get, Post, Put, Delete)
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		method := sel.Sel.Name

		// Check if it's an HTTP method
		httpMethods := map[string]bool{
			"Get": true, "Post": true, "Put": true, "Delete": true, "Patch": true, "Options": true, "Head": true,
		}

		if httpMethods[method] {
			route.Method = strings.ToUpper(method)
			route.HasAuthMiddleware = containsSelectorCall(sel.X, "Auth")

			// Extract path and handler from arguments
			if len(call.Args) >= 2 {
				if lit, ok := call.Args[0].(*ast.BasicLit); ok {
					route.Path = strings.Trim(lit.Value, "\"")
				}

				// Handle different types of handler arguments
				switch handler := call.Args[1].(type) {
				case *ast.SelectorExpr:
					// Direct controller method: controllerVar.Method
					handlerTypeName := ""
					if ident, ok := handler.X.(*ast.Ident); ok {
						handlerTypeName = ident.Name
					}
					if realType, ok := varTypeMap[handlerTypeName]; ok {
						handlerTypeName = realType
					}
					handlerStr := fmt.Sprintf("%s.%s", handlerTypeName, handler.Sel.Name)
					route.Handler = handlerStr

					// Parse OpenAPI annotations from controller method
					if info, ok := globalHandlerMap[handlerStr]; ok {
						if annotation := parseOpenAPIAnnotations(info.FilePath, info.MethodName); annotation != nil {
							// Use annotation data if available
							if annotation.Summary != "" {
								route.Summary = annotation.Summary
							}
							if annotation.Description != "" {
								route.Description = annotation.Description
							}
							if len(annotation.Tags) > 0 {
								route.Tags = annotation.Tags
							}
							if len(annotation.Parameters) > 0 {
								route.Parameters = annotation.Parameters
							}
							if annotation.RequestBody != nil {
								if route.RequestBody != nil {
									for ct, rmt := range route.RequestBody.Content {
										amt, exists := annotation.RequestBody.Content[ct]
										if exists {
											if amt.Schema.Ref == "" && amt.Schema.Type == "" {
												amt.Schema = rmt.Schema
												annotation.RequestBody.Content[ct] = amt
											}
										} else {
											annotation.RequestBody.Content[ct] = rmt
										}
									}
								}
								route.RequestBody = annotation.RequestBody
							}
							if len(annotation.Responses) > 0 {
								defaultResp := generateDefaultResponses(route.Method, route.Path)
								for code, resp := range annotation.Responses {
									if dResp, ok := defaultResp[code]; ok {
										for ct, mt := range resp.Content {
											if mt.Schema.Ref == "" && mt.Schema.Type == "" {
												if dMt, ok := dResp.Content[ct]; ok && (dMt.Schema.Ref != "" || dMt.Schema.Type != "") {
													mt.Schema = dMt.Schema
													resp.Content[ct] = mt
												}
											}
										}
										if resp.Description == "" {
											resp.Description = dResp.Description
										}
									}
									annotation.Responses[code] = resp
								}
								route.Responses = annotation.Responses
							}
							if len(annotation.Security) > 0 {
								route.Security = annotation.Security
							}
							if annotation.OperationID != "" {
								route.OperationID = annotation.OperationID
							}
							if annotation.Deprecated {
								route.Deprecated = true
							}
							if annotation.IsPublic {
								route.IsPublic = true
							}

							// If @Router annotation specifies a different path/method, use it
							if annotation.Router.Path != "" && annotation.Router.Method != "" {
								route.Path = annotation.Router.Path
								route.Method = annotation.Router.Method
							}
						}
					}

				case *ast.FuncLit:
					// Inline handlers have no controller annotations, but still receive
					// path parameters and default responses below.
				}
			}
		}
	}

	if route.Path != "" {
		if len(route.Parameters) == 0 {
			route.Parameters = extractPathParameters(route.Path)
		}
		if len(route.Responses) == 0 {
			route.Responses = generateDefaultResponses(route.Method, route.Path)
		}
		if route.RequestBody == nil && (route.Method == "POST" || route.Method == "PUT" || route.Method == "PATCH") {
			route.RequestBody = generateRequestBodyFromPath(route.Path, route.Method)
		}
	}

	// Fallback: if no tags, use first path segment after /api/ as tag
	if len(route.Tags) == 0 && route.Path != "" {
		segments := strings.Split(strings.Trim(route.Path, "/"), "/")
		if len(segments) > 1 { // skip api/v1
			route.Tags = []string{segments[1]}
		} else if len(segments) > 0 {
			route.Tags = []string{segments[len(segments)-1]}
		} else {
			route.Tags = []string{"default"}
		}
	}

	return route
}

func containsSelectorCall(node ast.Node, selectorName string) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		selector, ok := n.(*ast.SelectorExpr)
		if ok && selector.Sel.Name == selectorName {
			found = true
			return false
		}
		return !found
	})
	return found
}

func extractDescriptionFromComments(node ast.Node, fset *token.FileSet) string {
	// Production-grade comment parsing for OpenAPI documentation

	// Get the position of the node
	pos := fset.Position(node.Pos())

	// Read the source file to extract comments
	sourceFile, err := os.ReadFile(pos.Filename)
	if err != nil {
		return "API endpoint"
	}

	lines := strings.Split(string(sourceFile), "\n")
	if pos.Line <= 0 || pos.Line > len(lines) {
		return "API endpoint"
	}

	// Look for comments above the function
	var comments []string
	for i := pos.Line - 2; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if after, ok := strings.CutPrefix(line, "//"); ok {
			comment := after
			comment = strings.TrimSpace(comment)

			// Skip common non-documentation comments
			if strings.HasPrefix(comment, "@") ||
				strings.HasPrefix(comment, "TODO") ||
				strings.HasPrefix(comment, "FIXME") ||
				strings.HasPrefix(comment, "nolint") {
				continue
			}

			// Check for OpenAPI/Swagger annotations
			if after, ok := strings.CutPrefix(comment, "Summary:"); ok {
				return strings.TrimSpace(after)
			}
			if after, ok := strings.CutPrefix(comment, "Description:"); ok {
				return strings.TrimSpace(after)
			}

			// Collect regular comments
			if comment != "" {
				comments = append([]string{comment}, comments...)
			}
		} else if line != "" {
			// Stop at non-comment, non-empty line
			break
		}
	}

	// Join comments into description
	if len(comments) > 0 {
		description := strings.Join(comments, " ")
		// Clean up the description
		description = strings.ReplaceAll(description, "\n", " ")
		description = strings.ReplaceAll(description, "\t", " ")
		// Remove multiple spaces
		for strings.Contains(description, "  ") {
			description = strings.ReplaceAll(description, "  ", " ")
		}
		return strings.TrimSpace(description)
	}

	return "API endpoint"
}

func generateDefaultResponses(method, path string) map[string]Response {
	responses := make(map[string]Response)

	switch method {
	case "GET":
		// Check if this is a list endpoint (plural resource without ID)
		if strings.HasSuffix(path, "s") && !strings.Contains(path, "{") {
			// List endpoint with pagination
			responses["200"] = Response{
				Description: "Success",
				Content: map[string]MediaType{
					"application/json": {Schema: Schema{Ref: "#/components/schemas/PaginatedResponse"}},
				},
			}
		} else {
			// Single resource endpoint
			responses["200"] = Response{
				Description: "Success",
				Content: map[string]MediaType{
					"application/json": {Schema: Schema{Ref: "#/components/schemas/APIResponse"}},
				},
			}
		}
		responses["401"] = Response{Description: "Unauthorized"}
		responses["403"] = Response{Description: "Forbidden"}

		// Add 404 for single resource endpoints
		if strings.Contains(path, "{") {
			responses["404"] = Response{Description: "Not found"}
		}
	case "POST":
		responses["201"] = Response{
			Description: "Created",
			Content: map[string]MediaType{
				"application/json": {Schema: Schema{Ref: "#/components/schemas/APIResponse"}},
			},
		}
		responses["400"] = Response{
			Description: "Bad request",
			Content: map[string]MediaType{
				"application/json": {Schema: Schema{Ref: "#/components/schemas/ErrorResponse"}},
			},
		}
		responses["401"] = Response{Description: "Unauthorized"}
		responses["403"] = Response{Description: "Forbidden"}
		responses["422"] = Response{
			Description: "Validation error",
			Content: map[string]MediaType{
				"application/json": {Schema: Schema{Ref: "#/components/schemas/ValidationErrorResponseMap"}},
			},
		}
	case "PUT", "PATCH":
		responses["200"] = Response{
			Description: "Updated",
			Content: map[string]MediaType{
				"application/json": {Schema: Schema{Ref: "#/components/schemas/APIResponse"}},
			},
		}
		responses["400"] = Response{
			Description: "Bad request",
			Content: map[string]MediaType{
				"application/json": {Schema: Schema{Ref: "#/components/schemas/ErrorResponse"}},
			},
		}
		responses["401"] = Response{Description: "Unauthorized"}
		responses["403"] = Response{Description: "Forbidden"}
		responses["404"] = Response{Description: "Not found"}
		responses["422"] = Response{
			Description: "Validation error",
			Content: map[string]MediaType{
				"application/json": {Schema: Schema{Ref: "#/components/schemas/ValidationErrorResponseMap"}},
			},
		}
	case "HEAD":
		responses["200"] = Response{Description: "Success"}
	case "OPTIONS":
		responses["204"] = Response{Description: "Supported request methods"}
	case "DELETE":
		responses["204"] = Response{Description: "Deleted"}
		responses["401"] = Response{Description: "Unauthorized"}
		responses["403"] = Response{Description: "Forbidden"}
		responses["404"] = Response{Description: "Not found"}
	}

	return responses
}

func extractPathParameters(path string) []Parameter {
	var params []Parameter

	// Extract path parameters like {id}
	re := regexp.MustCompile(`\{([^}]+)\}`)
	matches := re.FindAllStringSubmatch(path, -1)

	for _, match := range matches {
		paramName := match[1]
		params = append(params, Parameter{
			Name:        paramName,
			In:          "path",
			Description: fmt.Sprintf("%s identifier", paramName),
			Required:    true,
			Schema:      Schema{Type: "string", Format: "ulid"},
		})
	}

	return params
}

// generateRequestBodyFromPath provides fallback request body generation for paths without annotations
func generateRequestBodyFromPath(path, method string) *RequestBody {
	// Determine request schema based on path and method
	var schemaRef string

	if strings.Contains(path, "/auth/login") {
		schemaRef = "#/components/schemas/LoginRequest"
	} else if strings.Contains(path, "/auth/register") {
		schemaRef = "#/components/schemas/RegisterRequest"
	} else if strings.Contains(path, "/auth/forgot-password") {
		schemaRef = "#/components/schemas/ForgotPasswordRequest"
	} else if strings.Contains(path, "/auth/reset-password") {
		schemaRef = "#/components/schemas/ResetPasswordRequest"
	} else if strings.Contains(path, "/users") {
		switch method {
		case "POST":
			schemaRef = "#/components/schemas/CreateUserRequest"
		case "PUT":
			schemaRef = "#/components/schemas/UpdateUserRequest"
		}
	}

	if schemaRef != "" {
		return &RequestBody{
			Description: "Request data",
			Required:    true,
			Content: map[string]MediaType{
				"application/json": {Schema: Schema{Ref: schemaRef}},
			},
		}
	}

	return nil
}

func parseModelsFromDirectory(dir string) map[string]StructInfo {
	models := make(map[string]StructInfo)

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.HasSuffix(path, ".go") {
			fileModels := parseModelsFromFile(path)
			maps.Copy(models, fileModels)
		}
		return nil
	})

	if err != nil {
		log.Printf("Error walking models directory: %v\n", err)
	}

	return models
}

func parseModelsFromFile(filename string) map[string]StructInfo {
	models := make(map[string]StructInfo)

	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	if err != nil {
		log.Printf("Error parsing model file %s: %v\n", filename, err)
		return models
	}

	ast.Inspect(node, func(n ast.Node) bool {
		if typeDecl, ok := n.(*ast.TypeSpec); ok {
			if structType, ok := typeDecl.Type.(*ast.StructType); ok {
				model := parseStructType(typeDecl, structType, fset)
				if model.Name != "" {
					models[model.Name] = model
				}
			}
		}
		return true
	})

	return models
}

func parseStructType(typeDecl *ast.TypeSpec, structType *ast.StructType, fset *token.FileSet) StructInfo {
	model := StructInfo{
		Name:       typeDecl.Name.Name,
		Properties: make(map[string]Schema),
		Required:   []string{},
	}

	// Extract description from comments
	model.Description = extractStructDescription(typeDecl, fset)

	// Parse struct fields
	for _, field := range structType.Fields.List {
		if len(field.Names) > 0 {
			fieldInfo := parseField(field, fset)

			if fieldInfo.Name != "" {
				model.Properties[fieldInfo.Name] = convertFieldToSchema(fieldInfo)
				if fieldInfo.Required {
					model.Required = append(model.Required, fieldInfo.Name)
				}
			}
		}
	}

	return model
}

func extractStructDescription(typeDecl *ast.TypeSpec, fset *token.FileSet) string {
	// Look for @Description comment
	if typeDecl.Doc != nil {
		for _, comment := range typeDecl.Doc.List {
			if strings.Contains(comment.Text, "@Description") {
				// Extract description from comment
				re := regexp.MustCompile(`@Description\s+(.+)`)
				if matches := re.FindStringSubmatch(comment.Text); len(matches) > 1 {
					return strings.TrimSpace(matches[1])
				}
			}
		}
		// Fallback to standard doc comments (excluding any annotations)
		var docLines []string
		for _, comment := range typeDecl.Doc.List {
			text := strings.TrimSpace(strings.TrimPrefix(comment.Text, "//"))
			if !strings.HasPrefix(text, "@") && text != "" {
				docLines = append(docLines, text)
			}
		}
		if len(docLines) > 0 {
			return strings.Join(docLines, " ")
		}
	}

	// Fallback to struct name
	return fmt.Sprintf("%s model", typeDecl.Name.Name)
}

func parseField(field *ast.Field, fset *token.FileSet) FieldInfo {
	fieldInfo := FieldInfo{
		Name:        "",
		Type:        "",
		Description: "",
		Required:    false,
		Validation:  make(map[string]any),
	}

	// Extract field name from struct tags (json tag preferred)
	if len(field.Names) > 0 {
		fieldInfo.Name = field.Names[0].Name // Default to struct field name

		// Try to extract JSON tag name
		if field.Tag != nil {
			tag := strings.Trim(field.Tag.Value, "`")

			// Look for json tag first
			if jsonRe := regexp.MustCompile(`json:"([^,"]+)`); jsonRe.MatchString(tag) {
				if matches := jsonRe.FindStringSubmatch(tag); len(matches) > 1 {
					jsonName := strings.TrimSpace(matches[1])
					if jsonName == "-" {
						fieldInfo.Name = ""
						return fieldInfo
					}
					fieldInfo.Name = jsonName
				}
			} else if formRe := regexp.MustCompile(`form:"([^,"]+)`); formRe.MatchString(tag) {
				// Fallback to form tag if json tag not found
				if matches := formRe.FindStringSubmatch(tag); len(matches) > 1 {
					formName := strings.TrimSpace(matches[1])
					if formName == "-" {
						fieldInfo.Name = ""
						return fieldInfo
					}
					fieldInfo.Name = formName
				}
			}
		}
	}

	// Extract field type
	fieldInfo.Type = extractFieldType(field.Type)

	// Extract description and validation from comments
	if field.Doc != nil {
		for _, comment := range field.Doc.List {
			text := comment.Text

			// Extract @Description
			if strings.Contains(text, "@Description") {
				re := regexp.MustCompile(`@Description\s+(.+)`)
				if matches := re.FindStringSubmatch(text); len(matches) > 1 {
					fieldInfo.Description = strings.TrimSpace(matches[1])
				}
			}

			// Extract @Example or @example
			if strings.Contains(strings.ToLower(text), "@example") {
				re := regexp.MustCompile(`(?i)@example\s+(.+)`)
				if matches := re.FindStringSubmatch(text); len(matches) > 1 {
					exampleVal := strings.TrimSpace(matches[1])
					// Handle quoted strings
					if strings.HasPrefix(exampleVal, "\"") && strings.HasSuffix(exampleVal, "\"") {
						exampleVal = strings.Trim(exampleVal, "\"")
					}
					fieldInfo.Example = exampleVal
				}
			}

			// Extract validation tags
			if strings.Contains(text, "binding:") {
				re := regexp.MustCompile(`binding:"([^"]+)"`)
				if matches := re.FindStringSubmatch(text); len(matches) > 1 {
					validation := matches[1]
					if strings.Contains(validation, "required") {
						fieldInfo.Required = true
					}
					if strings.Contains(validation, "min=") {
						re := regexp.MustCompile(`min=(\d+)`)
						if matches := re.FindStringSubmatch(validation); len(matches) > 1 {
							fieldInfo.Validation["minLength"] = matches[1]
						}
					}
				}
			}
		}
	}

	// Extract validation from struct tags
	if field.Tag != nil {
		tag := strings.Trim(field.Tag.Value, "`")
		if strings.Contains(tag, "binding:") {
			re := regexp.MustCompile(`binding:"([^"]+)"`)
			if matches := re.FindStringSubmatch(tag); len(matches) > 1 {
				validation := matches[1]
				if strings.Contains(validation, "required") {
					fieldInfo.Required = true
				}
				if matches := regexp.MustCompile(`(?:^|,)min=(\d+)`).FindStringSubmatch(validation); len(matches) > 1 {
					fieldInfo.Validation["minLength"] = matches[1]
				}
			}
		}
	}

	// Fallback to plain comment or doc comment if description is still empty
	if fieldInfo.Description == "" {
		if field.Comment != nil && len(field.Comment.List) > 0 {
			text := strings.TrimSpace(strings.TrimPrefix(field.Comment.List[0].Text, "//"))
			if !strings.HasPrefix(text, "@") && text != "" {
				fieldInfo.Description = text
			}
		} else if field.Doc != nil {
			var docLines []string
			for _, comment := range field.Doc.List {
				text := strings.TrimSpace(strings.TrimPrefix(comment.Text, "//"))
				if !strings.HasPrefix(text, "@") && text != "" {
					docLines = append(docLines, text)
				}
			}
			if len(docLines) > 0 {
				fieldInfo.Description = strings.Join(docLines, " ")
			}
		}
	}

	return fieldInfo
}

func extractFieldType(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return "*" + extractFieldType(t.X)
	case *ast.ArrayType:
		return "[]" + extractFieldType(t.Elt)
	case *ast.SelectorExpr:
		return fmt.Sprintf("%s.%s", extractFieldType(t.X), t.Sel.Name)
	case *ast.MapType:
		return fmt.Sprintf("map[%s]%s", extractFieldType(t.Key), extractFieldType(t.Value))
	default:
		return "interface{}"
	}
}

func convertFieldToSchema(field FieldInfo) Schema {
	schema := Schema{
		Description: field.Description,
		Example:     field.Example,
	}

	isPrimitive := func(t string) bool {
		baseType := t
		if strings.Contains(t, ".") {
			parts := strings.Split(t, ".")
			baseType = parts[len(parts)-1]
		}
		switch baseType {
		case "string", "int", "int8", "int16", "int32", "int64",
			"uint", "uint8", "uint16", "uint32", "uint64",
			"float32", "float64", "bool", "Time", "time.Time", "interface{}", "any",
			"UUID", "NullString", "NullInt64", "NullFloat64", "NullBool", "NullTime", "DeletedAt", "Json":
			return true
		default:
			return false
		}
	}

	dropPackage := func(t string) string {
		parts := strings.Split(t, ".")
		return parts[len(parts)-1]
	}

	// Convert Go type to OpenAPI type
	if isPrimitive(field.Type) {
		schema.Type = convertGoTypeToOpenAPIType(field.Type)
		if field.Type == "time.Time" {
			schema.Format = "date-time"
		}
	} else if strings.HasPrefix(field.Type, "[]") {
		schema.Type = "array"
		itemType := strings.TrimPrefix(field.Type, "[]")
		itemSchema := convertFieldToSchema(FieldInfo{Type: itemType})
		schema.Items = &itemSchema
	} else if after, ok := strings.CutPrefix(field.Type, "*"); ok {
		baseType := after
		if isPrimitive(baseType) {
			schema.Type = convertGoTypeToOpenAPIType(baseType)
		} else {
			schema.AllOf = []Schema{{Ref: "#/components/schemas/" + dropPackage(baseType)}}
		}
		schema.Nullable = true
	} else if strings.HasPrefix(field.Type, "map[") {
		schema.Type = "object"
		// Extract value type if possible (simple split)
		parts := strings.Split(field.Type, "]")
		if len(parts) > 1 {
			valType := strings.Join(parts[1:], "]")
			if after, ok := strings.CutPrefix(valType, "[]"); ok {
				itemType := after
				var itemSchema Schema
				if isPrimitive(itemType) {
					itemSchema = Schema{Type: convertGoTypeToOpenAPIType(itemType)}
				} else {
					itemSchema = Schema{Ref: "#/components/schemas/" + dropPackage(itemType)}
				}
				schema.AdditionalProperties = &Schema{
					Type:  "array",
					Items: &itemSchema,
				}
			} else {
				if isPrimitive(valType) {
					schema.AdditionalProperties = &Schema{Type: convertGoTypeToOpenAPIType(valType)}
				} else {
					schema.AdditionalProperties = &Schema{Ref: "#/components/schemas/" + dropPackage(valType)}
				}
			}
		}
	} else {
		ref := "#/components/schemas/" + dropPackage(field.Type)
		if schema.Description != "" || schema.Example != nil {
			schema.AllOf = []Schema{{Ref: ref}}
		} else {
			schema.Ref = ref
		}
	}

	// Apply validation rules
	if minLength, ok := field.Validation["minLength"]; ok {
		if min, ok := minLength.(string); ok {
			if value, err := strconv.Atoi(min); err == nil {
				schema.MinLength = &value
			}
		}
	}

	return schema
}

func convertGoTypeToOpenAPIType(goType string) string {
	baseType := strings.TrimPrefix(goType, "*")
	if strings.Contains(baseType, ".") {
		parts := strings.Split(baseType, ".")
		baseType = parts[len(parts)-1]
	}

	switch baseType {
	case "string", "UUID", "NullString", "DeletedAt", "NullTime":
		return "string"
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "NullInt64":
		return "integer"
	case "float64", "float32", "NullFloat64":
		return "number"
	case "bool", "NullBool":
		return "boolean"
	case "time.Time", "Time":
		return "string"
	case "interface{}", "any", "Json":
		return "object"
	default:
		return "string"
	}
}

func ensureReferencedSchemasExist(openAPI *OpenAPI) {
	referencedSchemas := make(map[string]bool)

	var extractRefs func(schema *Schema)
	extractRefs = func(schema *Schema) {
		if schema == nil {
			return
		}
		// If we encounter a ref, record it and parse it recursively if it exists
		if schema.Ref != "" && strings.HasPrefix(schema.Ref, "#/components/schemas/") {
			name := strings.TrimPrefix(schema.Ref, "#/components/schemas/")
			if !referencedSchemas[name] {
				referencedSchemas[name] = true
				// Check if it exists in components, and traverse it
				if compSchema, exists := openAPI.Components.Schemas[name]; exists {
					sCopy := compSchema
					extractRefs(&sCopy)
				}
			}
		}
		if schema.Items != nil {
			extractRefs(schema.Items)
		}
		for _, prop := range schema.Properties {
			propCopy := prop
			extractRefs(&propCopy)
		}
		for _, s := range schema.AllOf {
			sCopy := s
			extractRefs(&sCopy)
		}
		for _, s := range schema.OneOf {
			sCopy := s
			extractRefs(&sCopy)
		}
		for _, s := range schema.AnyOf {
			sCopy := s
			extractRefs(&sCopy)
		}
		if schema.AdditionalProperties != nil {
			if s, ok := schema.AdditionalProperties.(*Schema); ok {
				extractRefs(s)
			} else if s, ok := schema.AdditionalProperties.(Schema); ok {
				extractRefs(&s)
			}
		}
	}

	for _, pathItem := range openAPI.Paths {
		for _, op := range operationsInPathItem(pathItem) {
			if op == nil {
				continue
			}
			for _, param := range op.Parameters {
				paramCopy := param
				extractRefs(&paramCopy.Schema)
			}
			if op.RequestBody != nil {
				for _, content := range op.RequestBody.Content {
					contentCopy := content
					extractRefs(&contentCopy.Schema)
				}
			}
			for _, resp := range op.Responses {
				for _, content := range resp.Content {
					contentCopy := content
					extractRefs(&contentCopy.Schema)
				}
			}
		}
	}

	// Remove unreferenced schemas
	for name := range openAPI.Components.Schemas {
		if !referencedSchemas[name] {
			delete(openAPI.Components.Schemas, name)
		}
	}

	// Add missing schemas that were referenced
	for name := range referencedSchemas {
		if _, exists := openAPI.Components.Schemas[name]; !exists {
			openAPI.Components.Schemas[name] = Schema{
				Type:        "object",
				Description: "Auto-generated placeholder for missing schema reference: " + name,
			}
		}
	}
}

func parseRequestSchemas(dir string) map[string]Schema {
	schemas := make(map[string]Schema)

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.HasSuffix(path, ".go") {
			fileSchemas := parseRequestSchemasFromFile(path)
			maps.Copy(schemas, fileSchemas)
		}
		return nil
	})

	if err != nil {
		log.Printf("Error walking requests directory: %v\n", err)
	}

	return schemas
}

func evalRuleExpr(expr ast.Expr, varMap map[string]string) string {
	switch e := expr.(type) {
	case *ast.BasicLit:
		if e.Kind == token.STRING {
			val, err := strconv.Unquote(e.Value)
			if err == nil {
				return val
			}
			return strings.Trim(e.Value, `"`)
		}
	case *ast.BinaryExpr:
		if e.Op == token.ADD {
			return evalRuleExpr(e.X, varMap) + evalRuleExpr(e.Y, varMap)
		}
	case *ast.CallExpr:
		if se, ok := e.Fun.(*ast.SelectorExpr); ok {
			if ident, ok := se.X.(*ast.Ident); ok && ident.Name == "strings" && se.Sel.Name == "Join" {
				if len(e.Args) >= 2 {
					sep := evalRuleExpr(e.Args[1], varMap)
					if lit, ok := e.Args[0].(*ast.CompositeLit); ok {
						parts := make([]string, 0, len(lit.Elts))
						for _, elt := range lit.Elts {
							if v := evalRuleExpr(elt, varMap); v != "" {
								parts = append(parts, v)
							}
						}
						return strings.Join(parts, sep)
					}
				}
			}
		}
	case *ast.Ident:
		if varMap != nil {
			if val, ok := varMap[e.Name]; ok {
				return val
			}
		}
	}
	return ""
}

func extractRulesFromFunc(fn *ast.FuncDecl) map[string]string {
	rules := make(map[string]string)
	if fn.Body == nil {
		return rules
	}

	varMap := make(map[string]string)
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if assign, ok := n.(*ast.AssignStmt); ok {
			for i, lhs := range assign.Lhs {
				if ident, ok := lhs.(*ast.Ident); ok && i < len(assign.Rhs) {
					varMap[ident.Name] = evalRuleExpr(assign.Rhs[i], varMap)
				}
			}
		}
		return true
	})

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if kv, ok := n.(*ast.KeyValueExpr); ok {
			key := evalRuleExpr(kv.Key, varMap)
			if key != "" {
				val := evalRuleExpr(kv.Value, varMap)
				if val != "" {
					rules[key] = val
				}
			}
		}
		return true
	})

	return rules
}

func applyValidationRulesToSchema(schema *Schema, fieldName, ruleStr string) {
	if strings.Contains(fieldName, ".*.") {
		parts := strings.SplitN(fieldName, ".*.", 2)
		if arrProp, ok := schema.Properties[parts[0]]; ok && arrProp.Items != nil && arrProp.Items.Properties != nil {
			applyValidationRulesToSchema(arrProp.Items, parts[1], ruleStr)
			schema.Properties[parts[0]] = arrProp
			return
		}
	}

	prop, exists := schema.Properties[fieldName]
	if !exists {
		for pName, pVal := range schema.Properties {
			if strings.EqualFold(pName, fieldName) {
				prop = pVal
				fieldName = pName
				exists = true
				break
			}
		}
	}

	rules := strings.SplitSeq(ruleStr, "|")
	for rule := range rules {
		rule = strings.TrimSpace(rule)
		if rule == "required" {
			alreadyRequired := slices.Contains(schema.Required, fieldName)
			if !alreadyRequired {
				schema.Required = append(schema.Required, fieldName)
			}
		} else if rule == "numeric" {
			if prop.Type == "" || prop.Type == "string" {
				prop.Type = "number"
			}
		} else if rule == "integer" {
			prop.Type = "integer"
		} else if after, ok := strings.CutPrefix(rule, "min:"); ok {
			valStr := after
			if prop.Type == "number" || prop.Type == "integer" {
				if fVal, err := strconv.ParseFloat(valStr, 64); err == nil {
					prop.Minimum = &fVal
				}
			} else {
				if val, err := strconv.Atoi(valStr); err == nil && val >= 0 {
					prop.MinLength = &val
				}
			}
		} else if after, ok := strings.CutPrefix(rule, "max:"); ok {
			valStr := after
			if prop.Type == "number" || prop.Type == "integer" {
				if fVal, err := strconv.ParseFloat(valStr, 64); err == nil {
					prop.Maximum = &fVal
				}
			} else {
				if val, err := strconv.Atoi(valStr); err == nil && val >= 0 {
					prop.MaxLength = &val
				}
			}
		} else if after, ok := strings.CutPrefix(rule, "min_len:"); ok {
			valStr := after
			if val, err := strconv.Atoi(valStr); err == nil && val >= 0 {
				prop.MinLength = &val
			}
		} else if after, ok := strings.CutPrefix(rule, "max_len:"); ok {
			valStr := after
			if val, err := strconv.Atoi(valStr); err == nil && val >= 0 {
				prop.MaxLength = &val
			}
		} else if rule == "email" {
			prop.Format = "email"
		} else if rule == "uuid" {
			prop.Format = "uuid"
		} else if rule == "date" {
			prop.Format = "date"
		} else if rule == "date_time" {
			prop.Format = "date-time"
		} else if strings.HasPrefix(rule, "in:") {
			inSuffix := "value must be " + rule
			if prop.Description == "" {
				prop.Description = inSuffix
			} else if !strings.Contains(prop.Description, "value must be in:") && !strings.Contains(prop.Description, rule) {
				prop.Description = strings.TrimSuffix(prop.Description, ".") + ", " + inSuffix
			}
		}
	}
	if exists {
		schema.Properties[fieldName] = prop
	}
}

func parseRequestSchemasFromFile(filename string) map[string]Schema {
	schemas := make(map[string]Schema)

	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	if err != nil {
		log.Printf("Error parsing request file %s: %v\n", filename, err)
		return schemas
	}

	rulesByStruct := make(map[string]map[string]string)
	ast.Inspect(node, func(n ast.Node) bool {
		if fn, ok := n.(*ast.FuncDecl); ok && fn.Name.Name == "Rules" && fn.Recv != nil && len(fn.Recv.List) > 0 {
			recvType := extractFieldType(fn.Recv.List[0].Type)
			structName := strings.TrimPrefix(recvType, "*")
			fieldRules := extractRulesFromFunc(fn)
			if len(fieldRules) > 0 {
				rulesByStruct[structName] = fieldRules
			}
		}
		return true
	})

	ast.Inspect(node, func(n ast.Node) bool {
		if typeDecl, ok := n.(*ast.TypeSpec); ok {
			if structType, ok := typeDecl.Type.(*ast.StructType); ok {
				if strings.Contains(typeDecl.Name.Name, "Request") {
					schema := convertStructToSchema(typeDecl, structType, fset)
					if fieldRules, ok := rulesByStruct[typeDecl.Name.Name]; ok {
						for fieldName, ruleStr := range fieldRules {
							applyValidationRulesToSchema(&schema, fieldName, ruleStr)
						}
					}
					schemas[typeDecl.Name.Name] = schema
				}
			}
		}
		return true
	})

	return schemas
}

func parseResponseSchemas(dir string) map[string]Schema {
	schemas := make(map[string]Schema)

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.HasSuffix(path, ".go") {
			fileSchemas := parseResponseSchemasFromFile(path)
			maps.Copy(schemas, fileSchemas)
		}
		return nil
	})

	if err != nil {
		log.Printf("Error walking responses directory: %v\n", err)
	}

	return schemas
}

func parseResponseSchemasFromFile(filename string) map[string]Schema {
	schemas := make(map[string]Schema)

	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	if err != nil {
		log.Printf("Error parsing response file %s: %v\n", filename, err)
		return schemas
	}

	ast.Inspect(node, func(n ast.Node) bool {
		if typeDecl, ok := n.(*ast.TypeSpec); ok {
			if structType, ok := typeDecl.Type.(*ast.StructType); ok {
				if strings.Contains(typeDecl.Name.Name, "Response") {
					schema := convertStructToSchema(typeDecl, structType, fset)
					schemas[typeDecl.Name.Name] = schema
				}
			}
		}
		return true
	})

	return schemas
}

func convertStructToSchema(typeDecl *ast.TypeSpec, structType *ast.StructType, fset *token.FileSet) Schema {
	schema := Schema{
		Type:        "object",
		Description: extractStructDescription(typeDecl, fset),
		Properties:  make(map[string]Schema),
		Required:    []string{},
	}

	// Parse struct fields
	for _, field := range structType.Fields.List {
		if len(field.Names) > 0 {
			fieldInfo := parseField(field, fset)

			if fieldInfo.Name != "" {
				schema.Properties[fieldInfo.Name] = convertFieldToSchema(fieldInfo)
				if fieldInfo.Required {
					schema.Required = append(schema.Required, fieldInfo.Name)
				}
			}
		}
	}

	return schema
}

func buildPaths(openAPI *OpenAPI, routes []RouteInfo) {
	for _, route := range routes {
		pathItem := openAPI.Paths[route.Path]
		if len(route.Responses) == 0 {
			route.Responses = generateDefaultResponses(route.Method, route.Path)
		}

		// Reconcile path parameters
		re := regexp.MustCompile(`\{([^}]+)\}`)
		matches := re.FindAllStringSubmatch(route.Path, -1)

		validPathParams := make(map[string]bool)
		for _, match := range matches {
			validPathParams[match[1]] = true
		}

		var filteredParams []Parameter
		for _, p := range route.Parameters {
			if p.In == "path" && !validPathParams[p.Name] {
				// Remove path parameters that don't match the route template
				continue
			}
			if p.In == "path" {
				p.Required = true
			}
			filteredParams = append(filteredParams, p)
		}
		route.Parameters = filteredParams

		for _, match := range matches {
			paramName := match[1]
			found := false
			for _, p := range route.Parameters {
				if p.In == "path" && p.Name == paramName {
					found = true
					break
				}
			}
			if !found {
				// Path parameter is missing from annotations, add it implicitly
				route.Parameters = append(route.Parameters, Parameter{
					Name:        paramName,
					In:          "path",
					Description: fmt.Sprintf("%s identifier", paramName),
					Required:    true,
					Schema:      Schema{Type: "string"},
				})
			}
		}

		// Handle formData (convert to requestBody for OpenAPI 3.0)
		var formDataParams []Parameter
		var regularParams []Parameter

		for _, p := range route.Parameters {
			if p.In == "formData" {
				formDataParams = append(formDataParams, p)
			} else {
				regularParams = append(regularParams, p)
			}
		}

		route.Parameters = regularParams

		if len(formDataParams) > 0 {
			props := make(map[string]Schema)
			var required []string

			for _, p := range formDataParams {
				schema := p.Schema
				// Handle file type
				if schema.Type == "file" {
					schema.Type = "string"
					schema.Format = "binary"
				}
				props[p.Name] = schema
				if p.Required {
					required = append(required, p.Name)
				}
			}

			if route.RequestBody == nil {
				route.RequestBody = &RequestBody{
					Description: "Form data",
					Content: map[string]MediaType{
						"multipart/form-data": {
							Schema: Schema{
								Type:       "object",
								Properties: props,
								Required:   required,
							},
						},
					},
				}
			}
		}

		// Fix empty tags
		if len(route.Tags) == 0 || (len(route.Tags) == 1 && route.Tags[0] == "") {
			route.Tags = []string{"default"}
		}

		// Use custom operationID if provided, otherwise generate one
		operationID := route.OperationID
		if operationID == "" {
			operationID = generateOperationID(route.Method, route.Path)
		} else {
			operationID = regexp.MustCompile(`[^a-zA-Z0-9_]+`).ReplaceAllString(operationID, "")
		}

		// Patch empty summary/description
		summary := route.Summary
		description := route.Description
		if strings.TrimSpace(summary) == "" {
			summary = operationID
		}
		if strings.TrimSpace(description) == "" {
			description = "API endpoint"
		}

		operation := &Operation{
			Tags:        route.Tags,
			Summary:     summary,
			Description: description,
			OperationID: operationID,
			Parameters:  route.Parameters,
			RequestBody: route.RequestBody,
			Responses:   route.Responses,
			Deprecated:  route.Deprecated,
		}

		// Handle security based on annotations
		if route.IsPublic {
			// Explicitly marked as public - no security required
			operation.Security = []map[string][]string{}
		} else if len(route.Security) > 0 {
			// Use security from @Security annotations
			operation.Security = route.Security
		} else if route.HasAuthMiddleware {
			// Match the route's explicit authentication middleware.
			operation.Security = []map[string][]string{
				{"BearerAuth": {}},
			}
		} else {
			// No auth middleware or security annotation means the runtime route is public.
			operation.Security = []map[string][]string{}
		}

		switch route.Method {
		case "GET":
			pathItem.Get = operation
		case "POST":
			pathItem.Post = operation
		case "PUT":
			pathItem.Put = operation
		case "DELETE":
			pathItem.Delete = operation
		case "PATCH":
			pathItem.Patch = operation
		case "HEAD":
			pathItem.Head = operation
		case "OPTIONS":
			pathItem.Options = operation
		}

		openAPI.Paths[route.Path] = pathItem
	}
}

func operationsInPathItem(pathItem PathItem) []*Operation {
	return []*Operation{
		pathItem.Get,
		pathItem.Post,
		pathItem.Put,
		pathItem.Delete,
		pathItem.Patch,
		pathItem.Head,
		pathItem.Options,
	}
}

func addSchemas(openAPI *OpenAPI, models map[string]StructInfo, requests map[string]Schema, responses map[string]Schema) {
	// Add model schemas
	for name, model := range models {
		openAPI.Components.Schemas[name] = Schema{
			Type:        "object",
			Description: model.Description,
			Properties:  model.Properties,
			Required:    model.Required,
		}
	}

	// Add request schemas
	maps.Copy(openAPI.Components.Schemas, requests)

	// Add response schemas
	maps.Copy(openAPI.Components.Schemas, responses)

	// Add common response schemas if not already present
	if _, exists := openAPI.Components.Schemas["APIResponse"]; !exists {
		openAPI.Components.Schemas["APIResponse"] = Schema{
			Type:        "object",
			Description: "Standard API response format",
			Properties: map[string]Schema{
				"status": {
					Type:        "string",
					Description: "Response status",
					Example:     "success",
				},
				"message": {
					Type:        "string",
					Description: "Response message",
					Example:     "Operation completed successfully",
				},
				"data": {
					Type:        "object",
					Description: "Response data",
				},
				"timestamp": {
					Type:        "string",
					Format:      "date-time",
					Description: "Response timestamp",
					Example:     "2024-01-15T10:30:00Z",
				},
			},
			Required: []string{"status", "timestamp"},
		}
	}

	// Add paginated response schema
	if _, exists := openAPI.Components.Schemas["PaginatedResponse"]; !exists {
		openAPI.Components.Schemas["PaginatedResponse"] = Schema{
			Type:        "object",
			Description: "Paginated API response format with querybuilder support",
			Properties: map[string]Schema{
				"status": {
					Type:        "string",
					Description: "Response status",
					Example:     "success",
				},
				"message": {
					Type:        "string",
					Description: "Response message",
					Example:     "Data retrieved successfully",
				},
				"data": {
					Type:        "array",
					Description: "Array of items",
					Items: &Schema{
						Type:        "object",
						Description: "Resource item",
					},
				},
				"pagination": {
					Ref: "#/components/schemas/PaginationInfo",
				},
				"timestamp": {
					Type:        "string",
					Format:      "date-time",
					Description: "Response timestamp",
					Example:     "2024-01-15T10:30:00Z",
				},
			},
			Required: []string{"status", "data", "pagination", "timestamp"},
		}
	}

	// Add pagination info schema
	if _, exists := openAPI.Components.Schemas["PaginationInfo"]; !exists {
		openAPI.Components.Schemas["PaginationInfo"] = Schema{
			Type:        "object",
			Description: "Pagination metadata for querybuilder responses",
			Properties: map[string]Schema{
				"type": {
					Type:        "string",
					Description: "Type of pagination used",
					Enum:        []any{"offset", "cursor"},
					Example:     "offset",
				},
				"count": {
					Type:        "integer",
					Description: "Number of items in current page",
					Example:     20,
				},
				"limit": {
					Type:        "integer",
					Description: "Maximum items per page",
					Example:     20,
				},
				"has_next": {
					Type:        "boolean",
					Description: "Whether there are more items after current page",
					Example:     true,
				},
				"has_prev": {
					Type:        "boolean",
					Description: "Whether there are items before current page",
					Example:     false,
				},
				// Offset pagination fields
				"current_page": {
					Type:        "integer",
					Description: "Current page number (offset pagination only)",
					Example:     1,
					Nullable:    true,
				},
				"last_page": {
					Type:        "integer",
					Description: "Last page number (offset pagination only)",
					Example:     5,
					Nullable:    true,
				},
				"per_page": {
					Type:        "integer",
					Description: "Items per page (offset pagination only)",
					Example:     20,
					Nullable:    true,
				},
				"total": {
					Type:        "integer",
					Description: "Total number of items (offset pagination only)",
					Example:     100,
					Nullable:    true,
				},
				"from": {
					Type:        "integer",
					Description: "Starting item number (offset pagination only)",
					Example:     1,
					Nullable:    true,
				},
				"to": {
					Type:        "integer",
					Description: "Ending item number (offset pagination only)",
					Example:     20,
					Nullable:    true,
				},
				// Cursor pagination fields
				"next_cursor": {
					Type:        "string",
					Description: "Cursor for next page (cursor pagination only)",
					Example:     "eyJpZCI6MTIzfQ==",
					Nullable:    true,
				},
				"prev_cursor": {
					Type:        "string",
					Description: "Cursor for previous page (cursor pagination only)",
					Example:     "eyJpZCI6MTAwfQ==",
					Nullable:    true,
				},
			},
			Required: []string{"type", "count", "limit", "has_next", "has_prev"},
		}
	}

	// Add filter group schema for complex filtering
	if _, exists := openAPI.Components.Schemas["FilterGroup"]; !exists {
		openAPI.Components.Schemas["FilterGroup"] = Schema{
			Type:        "object",
			Description: "Filter group for complex querybuilder filtering",
			Properties: map[string]Schema{
				"operator": {
					Type:        "string",
					Description: "Logical operator for combining conditions",
					Enum:        []any{"AND", "OR"},
					Example:     "AND",
				},
				"conditions": {
					Type:        "array",
					Description: "Array of filter conditions",
					Items: &Schema{
						Ref: "#/components/schemas/FilterCondition",
					},
				},
				"groups": {
					Type:        "array",
					Description: "Nested filter groups",
					Items: &Schema{
						Ref: "#/components/schemas/FilterGroup",
					},
				},
			},
			Required: []string{"operator"},
		}
	}

	// Add filter condition schema
	if _, exists := openAPI.Components.Schemas["FilterCondition"]; !exists {
		openAPI.Components.Schemas["FilterCondition"] = Schema{
			Type:        "object",
			Description: "Individual filter condition for querybuilder",
			Properties: map[string]Schema{
				"field": {
					Type:        "string",
					Description: "Field name to filter on",
					Example:     "name",
				},
				"operator": {
					Type:        "string",
					Description: "Comparison operator",
					Enum:        []any{"=", "!=", ">", ">=", "<", "<=", "LIKE", "NOT LIKE", "IN", "NOT IN", "BETWEEN", "IS NULL", "IS NOT NULL"},
					Example:     "LIKE",
				},
				"value": {
					Description: "Value to compare against",
					Example:     "%john%",
				},
			},
			Required: []string{"field", "operator"},
		}
	}
}

func addSecuritySchemes(openAPI *OpenAPI) {
	openAPI.Components.SecuritySchemes = map[string]SecurityScheme{
		"BearerAuth": {
			Type:         "http",
			Scheme:       "bearer",
			BearerFormat: "JWT",
			Description:  "JWT token for API authentication",
		},
		"apiKey": {
			Type:        "apiKey",
			Name:        "X-API-Key",
			In:          "header",
			Description: "API key for authentication",
		},
		"oauth2": {
			Type:        "oauth2",
			Description: "OAuth2 authentication",
			Flows: map[string]OAuth2Flow{
				"authorizationCode": {
					AuthorizationURL: "https://api.goravel.com/oauth/authorize",
					TokenURL:         "https://api.goravel.com/oauth/token",
					Scopes:           map[string]string{},
				},
				"clientCredentials": {
					TokenURL: "https://api.goravel.com/oauth/token",
					Scopes:   map[string]string{},
				},
			},
		},
		"basicAuth": {
			Type:        "http",
			Scheme:      "basic",
			Description: "Basic HTTP authentication",
		},
	}
}

func generateOperationID(method, path string) string {
	// Convert path to camelCase operation ID
	parts := strings.Split(strings.Trim(path, "/"), "/")
	var result []string

	cleanPart := func(s string) string {
		s = regexp.MustCompile(`[^a-zA-Z0-9_]+`).ReplaceAllString(s, " ")
		s = strings.Title(s)
		return strings.ReplaceAll(s, " ", "")
	}

	for i, part := range parts {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			// Handle path parameters
			paramName := strings.Trim(part, "{}")
			if i == 0 {
				result = append(result, "get")
			}
			result = append(result, "by", cleanPart(paramName))
		} else {
			result = append(result, cleanPart(part))
		}
	}

	return cleanPart(strings.ToLower(method)) + strings.Join(result, "")
}

func validateOpenAPI(openAPI *OpenAPI) error {
	if openAPI == nil {
		return fmt.Errorf("document is nil")
	}
	if openAPI.OpenAPI == "" {
		return fmt.Errorf("OpenAPI version is required")
	}
	if len(openAPI.Paths) == 0 {
		return fmt.Errorf("at least one path is required")
	}

	operationIDs := make(map[string]string)
	for path, pathItem := range openAPI.Paths {
		operations := map[string]*Operation{
			"get": pathItem.Get, "post": pathItem.Post, "put": pathItem.Put,
			"delete": pathItem.Delete, "patch": pathItem.Patch,
			"head": pathItem.Head, "options": pathItem.Options,
		}
		for method, operation := range operations {
			if operation == nil {
				continue
			}
			if operation.OperationID == "" {
				return fmt.Errorf("%s %s has no operationId", strings.ToUpper(method), path)
			}
			if previous, exists := operationIDs[operation.OperationID]; exists {
				return fmt.Errorf("duplicate operationId %q on %s %s and %s", operation.OperationID, strings.ToUpper(method), path, previous)
			}
			operationIDs[operation.OperationID] = strings.ToUpper(method) + " " + path
			if len(operation.Responses) == 0 {
				return fmt.Errorf("%s %s has no responses", strings.ToUpper(method), path)
			}
			if operation.Security == nil {
				return fmt.Errorf("%s %s has ambiguous security; use an explicit requirement or empty override", strings.ToUpper(method), path)
			}
		}
	}

	var validateSchemaRef func(Schema) error
	validateSchemaRef = func(schema Schema) error {
		if after, ok := strings.CutPrefix(schema.Ref, "#/components/schemas/"); ok {
			name := after
			if _, exists := openAPI.Components.Schemas[name]; !exists {
				return fmt.Errorf("unresolved schema reference %q", schema.Ref)
			}
		}
		if schema.Items != nil {
			if err := validateSchemaRef(*schema.Items); err != nil {
				return err
			}
		}
		for _, property := range schema.Properties {
			if err := validateSchemaRef(property); err != nil {
				return err
			}
		}
		for _, item := range schema.AllOf {
			if err := validateSchemaRef(item); err != nil {
				return err
			}
		}
		for _, item := range schema.OneOf {
			if err := validateSchemaRef(item); err != nil {
				return err
			}
		}
		for _, item := range schema.AnyOf {
			if err := validateSchemaRef(item); err != nil {
				return err
			}
		}
		if additional, ok := schema.AdditionalProperties.(*Schema); ok && additional != nil {
			return validateSchemaRef(*additional)
		}
		if additional, ok := schema.AdditionalProperties.(Schema); ok {
			return validateSchemaRef(additional)
		}
		return nil
	}

	for _, schema := range openAPI.Components.Schemas {
		if err := validateSchemaRef(schema); err != nil {
			return err
		}
	}
	for _, pathItem := range openAPI.Paths {
		for _, operation := range operationsInPathItem(pathItem) {
			if operation == nil {
				continue
			}
			for _, parameter := range operation.Parameters {
				if err := validateSchemaRef(parameter.Schema); err != nil {
					return err
				}
			}
			if operation.RequestBody != nil {
				for _, mediaType := range operation.RequestBody.Content {
					if err := validateSchemaRef(mediaType.Schema); err != nil {
						return err
					}
				}
			}
			for _, response := range operation.Responses {
				for _, mediaType := range response.Content {
					if err := validateSchemaRef(mediaType.Schema); err != nil {
						return err
					}
				}
			}
		}
	}

	return nil
}

func generateYAML(openAPI *OpenAPI, filename string) error {
	data, err := yaml.Marshal(openAPI)
	if err != nil {
		return fmt.Errorf("marshal OpenAPI YAML: %w", err)
	}

	// Post-process YAML to fix quoting issues with operators
	yamlString := string(data)
	yamlString = fixYAMLOperatorQuoting(yamlString)

	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		return fmt.Errorf("create OpenAPI output directory: %w", err)
	}
	if err := os.WriteFile(filename, []byte(yamlString), 0644); err != nil {
		return fmt.Errorf("write OpenAPI YAML %s: %w", filename, err)
	}
	return nil
}

// fixYAMLOperatorQuoting fixes YAML quoting issues with comparison operators
func fixYAMLOperatorQuoting(yamlContent string) string {
	// Fix unquoted operators that have special meaning in YAML
	operators := []string{"=", "<", "<="}

	for _, op := range operators {
		// Pattern: "- " + operator at end of line (with proper indentation)
		pattern := regexp.MustCompile(`(?m)^(\s+- )` + regexp.QuoteMeta(op) + `$`)
		replacement := "${1}'" + op + "'"
		yamlContent = pattern.ReplaceAllString(yamlContent, replacement)
	}

	return yamlContent
}

func generateJSON(openAPI *OpenAPI, filename string) error {
	data, err := json.MarshalIndent(openAPI, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal OpenAPI JSON: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		return fmt.Errorf("create OpenAPI output directory: %w", err)
	}
	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("write OpenAPI JSON %s: %w", filename, err)
	}
	return nil
}

// BuildHandlerMethodMap scans all controller files and builds a map of handler string to file/method
func BuildHandlerMethodMap(controllerDir string) map[string]HandlerMethodInfo {
	handlerMap := make(map[string]HandlerMethodInfo)
	_ = filepath.Walk(controllerDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(path, ".go") {
			fset := token.NewFileSet()
			node, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
			if err != nil {
				return nil
			}
			ast.Inspect(node, func(n ast.Node) bool {
				fn, ok := n.(*ast.FuncDecl)
				if !ok || fn.Recv == nil || len(fn.Recv.List) == 0 {
					return true
				}
				// Get receiver type name (e.g., (c *ProvinceController) -> ProvinceController)
				recv := fn.Recv.List[0]
				var typeName string
				switch t := recv.Type.(type) {
				case *ast.StarExpr:
					if ident, ok := t.X.(*ast.Ident); ok {
						typeName = ident.Name
					}
				case *ast.Ident:
					typeName = t.Name
				}
				if typeName != "" {
					handlerKey := fmt.Sprintf("%s.%s", typeName, fn.Name.Name)
					handlerMap[handlerKey] = HandlerMethodInfo{FilePath: path, MethodName: fn.Name.Name}
				}
				return true
			})
		}
		return nil
	})
	return handlerMap
}

// Declare global handler map
var globalHandlerMap map[string]HandlerMethodInfo

// Declare global example map
var globalExampleMap map[string]any

// BuildExampleMap scans all .go files in the given directory and builds a map of var/const name to its evaluated value
func BuildExampleMap(exampleDir string) map[string]any {
	exampleMap := make(map[string]any)
	if _, err := os.Stat(exampleDir); os.IsNotExist(err) {
		return exampleMap
	}
	_ = filepath.Walk(exampleDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			fset := token.NewFileSet()
			node, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return nil
			}
			for _, decl := range node.Decls {
				genDecl, ok := decl.(*ast.GenDecl)
				if !ok || (genDecl.Tok != token.VAR && genDecl.Tok != token.CONST) {
					continue
				}
				for _, spec := range genDecl.Specs {
					valSpec, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for i, name := range valSpec.Names {
						if i < len(valSpec.Values) {
							val := evalExprToInterface(valSpec.Values[i])
							if val != nil {
								// Store by simple name: "ExampleAuthSuccess"
								exampleMap[name.Name] = val
								// Also store by pkg-qualified name if package is e.g. "examples"
								if node.Name != nil && node.Name.Name != "" {
									exampleMap[node.Name.Name+"."+name.Name] = val
								}
								// Also store by parent directory name if e.g. "requests" or "responses"
								dirName := filepath.Base(filepath.Dir(path))
								exampleMap[dirName+"."+name.Name] = val
							}
						}
					}
				}
			}
		}
		return nil
	})
	return exampleMap
}

// findModuleExampleDirs discovers all directories matching
// <modulesRoot>/**/http/requests/examples and <modulesRoot>/**/http/responses/examples.
func findModuleExampleDirs(modulesRoot string) (requestDirs []string, responseDirs []string) {
	if _, err := os.Stat(modulesRoot); os.IsNotExist(err) {
		return nil, nil
	}

	_ = filepath.WalkDir(modulesRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() {
			return nil
		}

		name := d.Name()
		if name == ".git" || name == "node_modules" || name == "vendor" {
			return filepath.SkipDir
		}

		rel, err := filepath.Rel(modulesRoot, path)
		if err != nil {
			return nil
		}
		relSlash := filepath.ToSlash(rel)

		switch {
		case relSlash == "http/requests/examples" || strings.HasSuffix(relSlash, "/http/requests/examples"):
			requestDirs = append(requestDirs, path)
			return filepath.SkipDir
		case relSlash == "http/responses/examples" || strings.HasSuffix(relSlash, "/http/responses/examples"):
			responseDirs = append(responseDirs, path)
			return filepath.SkipDir
		}

		return nil
	})

	return requestDirs, responseDirs
}

// loadExampleMaps loads request and response examples from appRoot/http/{responses,requests}/examples
// and all modulesRoot/**/http/{responses,requests}/examples directories.
func loadExampleMaps(appRoot, modulesRoot string) map[string]any {
	allExamples := make(map[string]any)

	appRespDir := filepath.Join(appRoot, "http", "responses", "examples")
	log.Printf("Building response examples map from %s...", appRespDir)
	appRespExamples := BuildExampleMap(appRespDir)
	maps.Copy(allExamples, appRespExamples)
	log.Printf("Loaded %d response examples from %s", len(appRespExamples), appRespDir)

	appReqDir := filepath.Join(appRoot, "http", "requests", "examples")
	log.Printf("Building request examples map from %s...", appReqDir)
	appReqExamples := BuildExampleMap(appReqDir)
	maps.Copy(allExamples, appReqExamples)
	log.Printf("Loaded %d request examples from %s", len(appReqExamples), appReqDir)

	modReqDirs, modRespDirs := findModuleExampleDirs(modulesRoot)
	for _, dir := range modRespDirs {
		log.Printf("Building response examples map from %s...", dir)
		modRespExamples := BuildExampleMap(dir)
		maps.Copy(allExamples, modRespExamples)
		log.Printf("Loaded %d response examples from %s", len(modRespExamples), dir)
	}
	for _, dir := range modReqDirs {
		log.Printf("Building request examples map from %s...", dir)
		modReqExamples := BuildExampleMap(dir)
		maps.Copy(allExamples, modReqExamples)
		log.Printf("Loaded %d request examples from %s", len(modReqExamples), dir)
	}

	return allExamples
}

var varTypeMap map[string]string

func buildVarTypeMapFromDirectory(dir string) map[string]string {
	m := make(map[string]string)
	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(path, ".go") {
			fset := token.NewFileSet()
			node, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return nil
			}
			ast.Inspect(node, func(n ast.Node) bool {
				assign, ok := n.(*ast.AssignStmt)
				if !ok || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
					return true
				}
				ident, ok := assign.Lhs[0].(*ast.Ident)
				if !ok {
					return true
				}
				call, ok := assign.Rhs[0].(*ast.CallExpr)
				if !ok {
					return true
				}
				if fun, ok := call.Fun.(*ast.SelectorExpr); ok {
					// e.g., v1.NewProvinceController -> ProvinceController
					name := fun.Sel.Name
					if strings.HasPrefix(name, "New") && len(name) > 3 {
						typeName := name[3:]
						m[ident.Name] = typeName
					}
				}
				return true
			})
		}
		return nil
	})
	return m
}
