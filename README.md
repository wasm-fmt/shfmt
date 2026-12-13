[![Test](https://github.com/wasm-fmt/shfmt/actions/workflows/test.yml/badge.svg)](https://github.com/wasm-fmt/shfmt/actions/workflows/test.yml)

# shfmt for WebAssembly

Format shell scripts with `mvdan.cc/sh/v3`.
Use the JavaScript API or [load the component](#component-hosts) in a host such as Wasmtime.

## Install

[![npm](https://img.shields.io/npm/v/@wasm-fmt/shfmt)](https://www.npmjs.com/package/@wasm-fmt/shfmt)

```bash
npm install @wasm-fmt/shfmt
```

[![jsr.io](https://jsr.io/badges/@fmt/shfmt)](https://jsr.io/@fmt/shfmt)

```bash
npx jsr add @fmt/shfmt
```

## Usage

### Node.js, Deno and Bun

```javascript
import { format } from "@wasm-fmt/shfmt";

const source = `#!/bin/bash
echo "hello world"
`;
const formatted = format(source);
console.log(formatted);
```

Pass the path and options when formatting a script.

```javascript
const formatted = format(source, "script.sh", {
	indent: 2,
	binaryNextLine: true,
	switchCaseIndent: false,
	spaceRedirects: true,
	funcNextLine: false,
	minify: false,
	singleLine: false,
	simplify: true,
});
```

You can also pass options as the second argument.

```javascript
const formatted = format(source, {
	indent: 2,
	simplify: true,
});
```

Use `createConfig` to reuse settings across calls. Release the handle when you finish.

```javascript
import { createConfig, format, releaseConfig } from "@wasm-fmt/shfmt";

const source = "if true;then echo hello;fi\n";
const config = createConfig({
	indent: 2,
	simplify: true,
});

try {
	const formatted = format(source, "script.sh", config);
	console.log(formatted);
} finally {
	releaseConfig(config);
}
```

### Web

Call `init()` once before formatting. It fetches `shfmt.wasm` relative to the web module.

```javascript
import init, { format } from "@wasm-fmt/shfmt/web";

await init();

const source = `#!/bin/bash
echo "hello world"
`;

const formatted = format(source);
console.log(formatted);
```

### Vite

```javascript
import init, { format } from "@wasm-fmt/shfmt/vite";

await init();
console.log(format("if true;then echo hello;fi\n"));
```

## npm entry points

- `.` selects `./node` for Node.js and Bun, `./bundler` for Deno and Webpack, and `./esm` by default.
- `./node` loads the core from disk on import.
- `./esm` and `./bundler` require support for Wasm source phase imports (`import source`).
- `./web` and `./vite` expose `init()` and `initSync(bytesOrModule)`.
- `./factory` exports `createFormatter(bytesOrModule)` to create an independent instance from the core Wasm.
- `./wasm` resolves to `shfmt.wasm`, the core used by the JavaScript bindings.
- `./component` resolves to `shfmt.component.wasm` for Component Model hosts.

JSR exposes `@fmt/shfmt` and its `/node`, `/esm`, `/bundler`, `/web` and `/factory` subpaths.

## Component hosts

Choose a [GitHub release](https://github.com/wasm-fmt/shfmt/releases) that includes `shfmt.component.wasm`
or extract `package/shfmt.component.wasm` from the npm tarball.
Load this file directly in Wasmtime. It embeds `shfmt.wasm` and runs without Node.js.

The component implements the [Bridge `plugin` world](https://github.com/wasm-fmt/bridge/blob/v0.2.1/wit/bridge.wit)
from `wasm-fmt:bridge@0.2.0` and requires no host imports.

Call `formatter.format` with `ranges` set to `none` for a whole file. Set `config` to `none` for defaults
or encode a JSON object such as `{"indent":2}` as UTF-8 bytes for the `inline` variant.

## Build from source

Install Node.js (see `.node-version`), Rust with Cargo, and the Go and TinyGo versions in `.mise.toml`.
If TinyGo cannot find `wasm-opt`, install Binaryen and set `WASMOPT` to the path of `wasm-opt`.
Run these commands from the repository root to build both Wasm files and regenerate the JS bindings.

```sh
npm install --ignore-scripts --no-package-lock
version=$(node -p 'require("./package.json").devDependencies["@wasm-fmt/bindgen"]')
cargo install wasm-fmt-component --locked --version "$version"
npm run build
npm run test:node
```

## Credits

[shfmt](https://github.com/mvdan/sh) was created by [Daniel Martí](https://github.com/mvdan).
