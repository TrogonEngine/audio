module github.com/gogpu/audio

go 1.25.5

require (
	github.com/go-webgpu/goffi v0.6.8
	golang.org/x/sys v0.46.0
)

// Use the TrogonEngine forks at these versions so workspace checkouts still take precedence.
replace github.com/go-webgpu/goffi v0.6.8 => github.com/trogonengine/goffi v0.6.9-0-20261213003626-41d17de267ef
