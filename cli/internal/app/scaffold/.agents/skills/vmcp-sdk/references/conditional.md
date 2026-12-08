# Conditional

For an optional quality gate, declare quality in YAML even when skipped. Use an optional output field and test both branches.
```go
if repo.SonarKey != "" {
    gate, err := quality.Call(c, quality.Input{Key: repo.SonarKey})
    if err != nil { return Output{}, err }
    out.QualityGate = &gate.Status
}
```
Here out.QualityGate is a *string with omitempty. The skipped fixture omits the quality batch.
