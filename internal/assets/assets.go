package assets

import _ "embed"

// DefaultPFP is the image used on /start when the user has no profile photo.
//
//go:embed default_pfp.jpg
var DefaultPFP []byte
