# outputs

A cross-platform pure (almost) go library to get monitor information

## Usage

```go
package main

import (
  "fmt"
  "log"

  "github.com/codelif/outputs"
)


func main(){
	monitors, err := outputs.GetMonitors()
	if err != nil {
		log.Fatalln(err)
	}

  fmt.Printf("%+v\n", monitors)
}
```

### With Options

```go
monitors, err := outputs.GetMonitorsWith(outputs.Options{
  Backend: outputs.BackendAuto, // or outputs.BackendWayland / outputs.BackendX11
  // Normalize is a bitmask; zero uses the default normalization.
  Normalize: outputs.NormalizeForceOnePrimary | outputs.NormalizeStableSort | outputs.NormalizeInferScale,
  // Or disable everything:
  // Normalize: outputs.NormalizeNone,
})
```

Useful helpers:

```go
supported := outputs.ListBackends()
available := outputs.AvailableBackends()
```
