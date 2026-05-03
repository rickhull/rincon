package probe

type Status string

const (
  StatusOK      Status = "ok"
  StatusMissing Status = "missing"
  StatusInvalid Status = "invalid"
  StatusError   Status = "error"
)

type Result struct {
  Target string
  Status Status
  Detail string
}
