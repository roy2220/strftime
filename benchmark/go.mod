module github.com/roy2220/strftime/benchmark

go 1.25

require (
	github.com/itchyny/timefmt-go v0.1.9
	github.com/lestrrat-go/strftime v1.2.1
	github.com/roy2220/strftime v0.0.0
	github.com/stretchr/testify v1.12.1
)

require go.yaml.in/yaml/v3 v3.0.5 // indirect

replace github.com/roy2220/strftime => ../
