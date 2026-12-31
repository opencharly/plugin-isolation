// Command serve runs the plugin as a process of its own, on the descriptors core hands it.
package main

import (
	isolation "github.com/opencharly/plugin-isolation"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Serve(isolation.NewServer()) }
