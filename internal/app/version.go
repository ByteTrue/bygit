package app

// BuildVersion is the version reported when the packaged application does not
// provide one. Release builds may override it with
// -ldflags "-X bygit/internal/app.BuildVersion=VERSION".
var BuildVersion = "0.1.0-dev"

// DefaultUpdateFeed is the public release feed queried by the explicit
// Check for Updates command. Builds may point it at another feed, or set it to
// the empty string to ship without a configured update source, with
// -ldflags "-X bygit/internal/app.DefaultUpdateFeed=URL".
var DefaultUpdateFeed = "https://api.github.com/repos/ByteTrue/bygit/releases/latest"
