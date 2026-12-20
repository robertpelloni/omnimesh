// Command basic is the smallest outside-the-package consumer of omnimesh:
// it starts a node, announces it, and streams one asset to whoever is
// listening. Its job is to prove the genericity claim from the outside —
// if this stops compiling, the exported surface has drifted.
//
// Note the import alias: the package is named `net`, which collides with
// the stdlib, so a consumer that needs both must alias one of them. That
// friction is real and documented here rather than hidden (see TODO.md
// "Package name friction").
package main

import (
	"image"
	"image/color"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	omni "github.com/robertpelloni/omnimesh"
)

func main() {
	node := omni.GetMeshNode()
	node.StartNode("9900", nil, nil)
	log.Println("basic: mesh node up on :9900")

	beacon := omni.GetDiscoveryBeacon()
	beacon.StartBroadcasting(9900)
	defer beacon.StopBroadcasting()

	// Optional allowlist: admit only loopback in this example. Unset, every
	// peer that passes CheckOrigin is admitted.
	omni.AllowPeer = func(r *http.Request) bool {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		return err == nil && (host == "127.0.0.1" || host == "::1")
	}

	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	img.Set(1, 1, color.RGBA{B: 255, A: 255})
	omni.StreamAssetToMesh("hello.png", img)

	stopPulse := omni.StartPulse()
	defer stopPulse()

	log.Println("basic: running until interrupted (Ctrl+C to stop)")
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	select {
	case <-sig:
	case <-time.After(5 * time.Minute):
	}
	log.Println("basic: bye")
}
