package version

var (
	BuildVersion = "v0.1.0-dev"
	BuildCommit  = "unknown"
	BuildDate    = "unknown"

	// Aliases for compatibility
	Version   = BuildVersion
	GitCommit = BuildCommit
)

func GetVersion() string {
	return BuildVersion
}
