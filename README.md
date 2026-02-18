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
