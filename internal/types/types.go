package types

// DumperConfig holds the configuration for the CLI dumper.
type DumperConfig struct {
	DbType        string
	ConnStr       string
	OutputFile    string
	Compress      bool
	BatchSize     int
	MaxWorkers    int
	ExcludeTables string
}
