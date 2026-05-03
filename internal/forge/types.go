package forge

type FieldName string

const (
  FieldHostname    FieldName = "hostname"
  FieldDisplayName FieldName = "name"
  FieldCLI         FieldName = "cli"
)

func (f FieldName) String() string { return string(f) }
