module github.com/alumigo/schema

go 1.27

replace (
	github.com/alumigo/binder => ../binder
	github.com/alumigo/container => ../container
	github.com/alumigo/content_type => ../content_type
	github.com/alumigo/conversion => ../conversion
	github.com/alumigo/errors => ../errors
	github.com/alumigo/function => ../function
	github.com/alumigo/http_binder => ../http_binder
	github.com/alumigo/http_server => ../http_server
	github.com/alumigo/number => ../number
	github.com/alumigo/openapi => ../openapi
	github.com/alumigo/schema => ../schema
	github.com/alumigo/sonic => ../sonic
	github.com/alumigo/strings => ../strings
	github.com/alumigo/template => ../template
	github.com/alumigo/translator => ../translator
	github.com/alumigo/types => ../types
	github.com/alumigo/validator => ../validator
	github.com/alumigo/wrapper => ../wrapper
)

require (
	github.com/alumigo/types v0.0.0-00010101000000-000000000000
	github.com/fatih/structtag v1.2.0
	github.com/gookit/goutil v0.7.1
	github.com/samber/lo v1.51.0
	github.com/stretchr/testify v1.12.1
)

require (
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/text v0.27.0 // indirect
)
