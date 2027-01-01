module github.com/go-openapi/testify/v2/internal/testintegration/v2

go 1.26.0

require (
	github.com/go-openapi/testify/enable/colors/v2 v2.4.0
	github.com/go-openapi/testify/v2 v2.9.2
	pgregory.net/rapid v1.3.0
)

require (
	go.yaml.in/yaml/v4 v4.0.0
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/term v0.49.0 // indirect
)

replace (
	github.com/go-openapi/testify/enable/colors/v2 => ../../enable/colors
	github.com/go-openapi/testify/v2 => ../..
)
