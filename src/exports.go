package main

import bridge "github.com/wasm-fmt/bridge/fdk-go"

func init() {
	bridge.Export(bridge.NewConfigEngine[formatOptions](shfmtFormatter{}))
}

func main() {}
