module proptest

go 1.22.12

replace github.com/purpleclay/chomp => ../

require (
	github.com/purpleclay/chomp v0.0.0-00010101000000-000000000000
	github.com/stretchr/testify v1.12.1
	pgregory.net/rapid v1.2.0
)

require go.yaml.in/yaml/v3 v3.0.5 // indirect
