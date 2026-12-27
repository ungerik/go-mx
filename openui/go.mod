module unger.software/go-mx/openui

go 1.27.0

// go-mx is the parent module, co-developed in this repo. The workspace (go.work)
// resolves it locally; this replace makes non-workspace builds resolve it too.
replace unger.software/go-mx => ../

require (
	github.com/Aniket-508/openui-go v0.3.1
	github.com/domonda/go-errs v1.3.1
	unger.software/go-mx v0.0.0-00010101000000-000000000000
)

require github.com/domonda/go-pretty v1.0.0 // indirect
