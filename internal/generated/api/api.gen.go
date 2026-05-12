package api

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/gin-gonic/gin"
	"github.com/oapi-codegen/runtime"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

const (
	BearerAuthScopes bearerAuthContextKey = "BearerAuth.Scopes"
)

// Envelope defines model for Envelope.
type Envelope struct {
	Data    *map[string]interface{} `json:"data,omitempty"`
	Error   *ErrorBody              `json:"error,omitempty"`
	Meta    *map[string]interface{} `json:"meta,omitempty"`
	Success *bool                   `json:"success,omitempty"`
}

// ErrorBody defines model for ErrorBody.
type ErrorBody struct {
	Code    *int    `json:"code,omitempty"`
	Message *string `json:"message,omitempty"`
}

// bearerAuthContextKey is the context key for BearerAuth security scheme
type bearerAuthContextKey string

// PostAuthLoginJSONBody defines parameters for PostAuthLogin.
type PostAuthLoginJSONBody struct {
	Email    openapi_types.Email `json:"email"`
	Password string              `json:"password"`
}

// PostOrdersJSONBody defines parameters for PostOrders.
type PostOrdersJSONBody struct {
	Items []struct {
		ProductId *int `json:"product_id,omitempty"`
		Quantity  *int `json:"quantity,omitempty"`
	} `json:"items"`
	Notes           *string `json:"notes,omitempty"`
	ShippingAddress string  `json:"shipping_address"`
}

// PutOrdersIdStatusJSONBody defines parameters for PutOrdersIdStatus.
type PutOrdersIdStatusJSONBody struct {
	Reason *string `json:"reason,omitempty"`
	Status string  `json:"status"`
}

// GetProductsParams defines parameters for GetProducts.
type GetProductsParams struct {
	PageSize  *int    `form:"page_size,omitempty" json:"page_size,omitempty"`
	PageToken *string `form:"page_token,omitempty" json:"page_token,omitempty"`
}

// PostAuthLoginJSONRequestBody defines body for PostAuthLogin for application/json ContentType.
type PostAuthLoginJSONRequestBody PostAuthLoginJSONBody

// PostOrdersJSONRequestBody defines body for PostOrders for application/json ContentType.
type PostOrdersJSONRequestBody PostOrdersJSONBody

// PutOrdersIdStatusJSONRequestBody defines body for PutOrdersIdStatus for application/json ContentType.
type PutOrdersIdStatusJSONRequestBody PutOrdersIdStatusJSONBody

// ServerInterface represents all server handlers.
type ServerInterface interface {
	PostAuthLogin(c *gin.Context)
	PostOrders(c *gin.Context)
	PutOrdersIdStatus(c *gin.Context, id int)
	GetProducts(c *gin.Context, params GetProductsParams)
	GetUsersMe(c *gin.Context)
}

// ServerInterfaceWrapper converts contexts to parameters.
type ServerInterfaceWrapper struct {
	Handler            ServerInterface
	HandlerMiddlewares []MiddlewareFunc
	ErrorHandler       func(*gin.Context, error, int)
}

type MiddlewareFunc func(c *gin.Context)

// PostAuthLogin operation middleware
func (siw *ServerInterfaceWrapper) PostAuthLogin(c *gin.Context) {

	for _, middleware := range siw.HandlerMiddlewares {
		middleware(c)
		if c.IsAborted() {
			return
		}
	}

	siw.Handler.PostAuthLogin(c)
}

// PostOrders operation middleware
func (siw *ServerInterfaceWrapper) PostOrders(c *gin.Context) {

	c.Set(string(BearerAuthScopes), []string{})

	for _, middleware := range siw.HandlerMiddlewares {
		middleware(c)
		if c.IsAborted() {
			return
		}
	}

	siw.Handler.PostOrders(c)
}

// PutOrdersIdStatus operation middleware
func (siw *ServerInterfaceWrapper) PutOrdersIdStatus(c *gin.Context) {

	var err error
	_ = err

	var id int

	err = runtime.BindStyledParameterWithOptions("simple", "id", c.Param("id"), &id, runtime.BindStyledParameterOptions{ParamLocation: runtime.ParamLocationPath, Explode: false, Required: true, Type: "integer", Format: ""})
	if err != nil {
		siw.ErrorHandler(c, fmt.Errorf("Invalid format for parameter id: %w", err), http.StatusBadRequest)
		return
	}

	c.Set(string(BearerAuthScopes), []string{})

	for _, middleware := range siw.HandlerMiddlewares {
		middleware(c)
		if c.IsAborted() {
			return
		}
	}

	siw.Handler.PutOrdersIdStatus(c, id)
}

// GetProducts operation middleware
func (siw *ServerInterfaceWrapper) GetProducts(c *gin.Context) {

	var err error
	_ = err

	// Parameter object where we will unmarshal all parameters from the context
	var params GetProductsParams

	err = runtime.BindQueryParameterWithOptions("form", true, false, "page_size", c.Request.URL.Query(), &params.PageSize, runtime.BindQueryParameterOptions{Type: "integer", Format: ""})
	if err != nil {
		siw.ErrorHandler(c, fmt.Errorf("Invalid format for parameter page_size: %w", err), http.StatusBadRequest)
		return
	}

	err = runtime.BindQueryParameterWithOptions("form", true, false, "page_token", c.Request.URL.Query(), &params.PageToken, runtime.BindQueryParameterOptions{Type: "string", Format: ""})
	if err != nil {
		siw.ErrorHandler(c, fmt.Errorf("Invalid format for parameter page_token: %w", err), http.StatusBadRequest)
		return
	}

	for _, middleware := range siw.HandlerMiddlewares {
		middleware(c)
		if c.IsAborted() {
			return
		}
	}

	siw.Handler.GetProducts(c, params)
}

// GetUsersMe operation middleware
func (siw *ServerInterfaceWrapper) GetUsersMe(c *gin.Context) {

	c.Set(string(BearerAuthScopes), []string{})

	for _, middleware := range siw.HandlerMiddlewares {
		middleware(c)
		if c.IsAborted() {
			return
		}
	}

	siw.Handler.GetUsersMe(c)
}

// GinServerOptions provides options for the Gin server.
type GinServerOptions struct {
	BaseURL      string
	Middlewares  []MiddlewareFunc
	ErrorHandler func(*gin.Context, error, int)
}

// RegisterHandlers creates http.Handler with routing matching OpenAPI spec.
func RegisterHandlers(router gin.IRouter, si ServerInterface) {
	RegisterHandlersWithOptions(router, si, GinServerOptions{})
}

// RegisterHandlersWithOptions creates http.Handler with additional options
func RegisterHandlersWithOptions(router gin.IRouter, si ServerInterface, options GinServerOptions) {
	errorHandler := options.ErrorHandler
	if errorHandler == nil {
		errorHandler = func(c *gin.Context, err error, statusCode int) {
			c.JSON(statusCode, gin.H{"msg": err.Error()})
		}
	}

	wrapper := ServerInterfaceWrapper{
		Handler:            si,
		HandlerMiddlewares: options.Middlewares,
		ErrorHandler:       errorHandler,
	}

	router.POST(options.BaseURL+"/auth/login", wrapper.PostAuthLogin)
	router.POST(options.BaseURL+"/orders", wrapper.PostOrders)
	router.PUT(options.BaseURL+"/orders/:id/status", wrapper.PutOrdersIdStatus)
	router.GET(options.BaseURL+"/products", wrapper.GetProducts)
	router.GET(options.BaseURL+"/users/me", wrapper.GetUsersMe)
}

// Base64 encoded, compressed with deflate, json marshaled OpenAPI spec.
// Stored as a slice of fixed-width chunks rather than one concatenated
// const string: with thousands of chunks the chained `+` fold is several
// times slower for the Go compiler than parsing a slice literal.
var swaggerSpec = []string{
	"1JZNb9tID8e/ymD6HPoEauRuL4VvSZoW3m22QZJiD4lRMDOMNY00o5JUCm/g777gSE7s2vG+oFhsT5bF",
	"4X+G5G9I3VuXmjZFjMJ2fG/ZVdhAfjyOd1inFvW5pdQiScBs8SCgvzJXq03Xn9GJXRQWiRKp5X+EN3Zs",
	"n5WP6uUgXR7rosPk5+rR4BNS3DmHzCu265RqhGgXi2Jz+aPoxmld8rgiE6LgDKnfnBlmq0YWCnG2bQs9",
	"ErqOgszPNZBe+xCBkA46qfTfdf73NlEDYsf2598ubNFnNJ8/W+2DciXS2oUKh3iTcl6RHYVWQoqaPHMc",
	"BamlwGiOj1LTIDk0h+BuMXpzcDq5ihdVYBPYgGkp+c6p64sZgUe1m5tEBkyTfFcDrWjwnAWb/at4FZ89",
	"M28RpCPkq/jC7O2dDKsPyFVB0Klpb29sJtFji9FjFONTAyFy1v/ISFyY035/LswH8vkNRG9OYd5o8fd7",
	"7XMBQXMCrgoxi56l647FJHUxdbhBN3c1mgYizFA9B8dJvMMoiebmDBnpDjRQFTglVAubdIfEWNchzozv",
	"tIrGVehuU7fUODiavDEXBJEh54nV/ziyhm4UaeNS5MCC0c0NOErMy0gHibPDg6P+2DW+uAZGbyBjqq5C",
	"qc4ZOXhzMvk1h3/08fziw8nxmaFUo4po9YPUWv6tFbWF1Th6AF7uj/ZHymlqMUIb7Ni+2h/tv7KFbUGq",
	"DGAJnVRlnWYhZvITi/4q/zlHE2/H9jSxKKPv87LCEn7pkGV5XfTsGLMftG0dXPYsP3OKjy1h815hA6HW",
	"h5sl8P2b4tvLpMdl/prIb79pepxA6O348kHiwWO6eRPXXIQ6zC+4TZH7k/00Gv2tuHZ2q2UXzPuu39AP",
	"v/R9oWsaoLkdW00yRtGd0HSMlCmYoRhJtxhZcwMz1kBzz5iqe5np593l6y/Vd6tdEGzWH9btQzf5FPz2",
	"zvmlgyhB5tus29rz8AKIILf9mAR5Cw2F5Sq0bYizT+A9rQ+AJ5DZ8CiGqP4ZOi//FXSOCEHQr80VO75c",
	"nyiX08V0Fa/TGhwaMBG/Di3z+dcglWFJ7tbQY2f8/wpoAzmrqJX3wS9KFpCur3a3jbpugG7iz/uVeisJ",
	"GpRM6+W91Z6TW5EtbIQ85IK336a4WEnXBivT70U0IQwrNpF6CPRPQOrX/Qgd568S87H12op6WPr4zPO1",
	"KdxPxLCTmqEb5EhnuIWVdyjL+f8EJV86pPkjJi3M8BOH39HupKPY4Z076jb3h+pO/ytj4X1gMVDXpn1M",
	"0jLRD3nrU61Dg8sGd6U6f3GdoP1BGHyHYlxHpB+OeSa2lG5CjStJyBFpBrIu3S3RWd/4fXJQmzeYj6Yf",
	"h+Y8r7WF7agevqjHZVnruiqxjF+PXo9KaEN599Iupos/AgAA//8=",
}

// decodeSpec returns the embedded OpenAPI spec as raw JSON bytes,
// after base64-decoding and flate-decompressing the embedded blob.
func decodeSpec() ([]byte, error) {
	encoded := strings.Join(swaggerSpec, "")
	compressed, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("error base64 decoding spec: %w", err)
	}
	zr := flate.NewReader(bytes.NewReader(compressed))
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(zr); err != nil {
		return nil, fmt.Errorf("read flate: %w", err)
	}
	if err := zr.Close(); err != nil {
		return nil, fmt.Errorf("close flate reader: %w", err)
	}

	return buf.Bytes(), nil
}

var rawSpec = decodeSpecCached()

// a naive cache of the decoded OpenAPI spec
func decodeSpecCached() func() ([]byte, error) {
	data, err := decodeSpec()
	return func() ([]byte, error) {
		return data, err
	}
}

// Constructs a synthetic filesystem for resolving external references when loading openapi specifications.
func PathToRawSpec(pathToFile string) map[string]func() ([]byte, error) {
	res := make(map[string]func() ([]byte, error))
	if len(pathToFile) > 0 {
		res[pathToFile] = rawSpec
	}

	return res
}

func GetSpec() (swagger *openapi3.T, err error) {
	resolvePath := PathToRawSpec("")

	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = true
	loader.ReadFromURIFunc = func(loader *openapi3.Loader, url *url.URL) ([]byte, error) {
		pathToFile := url.String()
		pathToFile = path.Clean(pathToFile)
		getSpec, ok := resolvePath[pathToFile]
		if !ok {
			err1 := fmt.Errorf("path not found: %s", pathToFile)
			return nil, err1
		}
		return getSpec()
	}
	var specData []byte
	specData, err = rawSpec()
	if err != nil {
		return
	}
	swagger, err = loader.LoadFromData(specData)
	if err != nil {
		return
	}
	return
}

func GetSpecJSON() ([]byte, error) {
	return rawSpec()
}

func GetSwagger() (*openapi3.T, error) {
	return GetSpec()
}
