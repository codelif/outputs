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

### Watching for changes

`Watch` tells you when a monitor is plugged in, unplugged or reconfigured, so
you don't have to call `GetMonitors` on a timer. Linux only for now (Wayland and
X11); other platforms return `outputs.ErrNotImplemented`.

```go
changes, err := outputs.Watch(ctx)
if err != nil {
	log.Fatalln(err)
}

// query after Watch, so nothing slips in between
monitors, err := outputs.GetMonitors()

for range changes {
	monitors, err = outputs.GetMonitors()
	// ...
}
// closed: ctx ended or the connection was lost, call Watch again to reconnect
```

A value only means "something changed, query again". Use `WatchWith` to pick a
backend.

Useful helpers:

```go
supported := outputs.ListBackends()
available := outputs.AvailableBackends()
```
