# AGENTS.md

## Project Overview

Markdown Viewer is a Wails 3 desktop application for reading local Markdown files.
Go provides filesystem, window, file association, external-link, and file-watching
capabilities. The frontend provides Markdown rendering and the reading interface.

## Repository Layout

- `app.go`: Wails 3 service methods, document loading, asset loading, file
  watching, and single-instance file handling.
- `main.go`: Wails application setup, embedded frontend assets, drag-and-drop, and
  platform integration.
- `Taskfile.yml`: Wails 3 development, build, and platform task entry points.
- `build/config.yml`: Application metadata and file associations.
- `frontend/bindings/`: Generated Wails 3 service bindings; do not hand-edit.
- `frontend/src/main.js`: Markdown-it configuration, rendering, tabs, clipboard
  previews, outline navigation, themes, and reader interactions.
- `frontend/src/app.css`: Reader, toolbar, tabs, outline, dialog, responsive, and
  print styles.
- `frontend/src/style.css`: Base frontend styles and global reset rules.
- `frontend/package.json`: Vite scripts and frontend dependencies.
- `Makefile`: Build, cross-build, installer, packaging, clean, and test targets.
- `build/windows/installer/`: NSIS installer templates and helper definitions.

## Development

Install frontend dependencies and run the Vite frontend:

```bash
cd frontend
npm install
npm run dev
```

Run the Wails 3 application:

```bash
wails3 task dev
```

Required tooling includes Go 1.26+, Wails CLI v3 beta, and Node.js 20.19+ with
`npm`. Linux builds require GTK4 and WebKitGTK 6.0 development packages. Older
systems can use the v3 `gtk3` compatibility tag.

## Build Targets

The default build includes Linux amd64, Windows amd64, and Windows ARM64:

```bash
make build
```

The default package target builds those binaries, creates ZIP packages, and
creates Windows amd64 and ARM64 NSIS installers:

```bash
make package
```

Individual targets are available when only one artifact is needed:

```bash
make build-linux
make build-linux-arm64
make build-windows
make build-windows-arm64
make build-windows-installer
make build-windows-arm64-installer
make package-linux
make package-linux-arm64
make package-windows
make package-windows-arm64
make package-windows-installer
make package-windows-arm64-installer
```

Linux ARM64 is intentionally excluded from the default `make build` and
`make package` targets. It remains available through the dedicated targets and
requires ARM64 GTK4/WebKitGTK development libraries.

ARM64 compiler defaults:

- Linux ARM64: `aarch64-linux-gnu-gcc` and `aarch64-linux-gnu-g++`.

Override compilers with `CC` and `CXX`, or with the target-specific
`LINUX_ARM64_CC` and `LINUX_ARM64_CXX` variables. Windows ARM64 uses Go's pure
Go cross-compilation and requires no C/C++ cross compiler.

If Wails 3 is not in `PATH`, provide its location with
`WAILS3=/path/to/wails3`. Windows installer builds also require NSIS with
`makensis` in `PATH`.

## Frontend Behavior

- Markdown is parsed with `markdown-it`; HTML output is sanitized with an
  element and attribute allowlist and safe URL handling.
- Open files are managed in tabs and file changes trigger automatic re-rendering.
- When a file is re-rendered, preserve the current reader scroll position after
  image hydration and the next layout frame.
- The toolbar and empty state provide Markdown clipboard preview. Each paste
  creates a separate temporary tab named `剪贴板 Markdown N`; it never overwrites
  existing file or clipboard tabs and is not written to disk.
- Clipboard preview is available through `Ctrl+Shift+V` and does not support PDF
  export or file watching.
- Relative Markdown links and local images use the active file path. Clipboard
  previews have no file base path, so relative resources may not resolve.
- Keep existing theme, responsive layout, outline navigation, code highlighting,
  and print behavior when changing the reader.
- Fenced code blocks support the GitHub `details` syntax. An info string of
  `details` renders a collapsed `<details>` block; `summary="text"` sets the
  toggle label and `lang=<language>` or a bare language word enables
  highlighting.
- Block-level `<details>` and `<summary>` tags are parsed by the `html_details`
  block rule and their contents keep full Markdown parsing.
- A `<summary>` label must open and close on the same line, and the tags must sit
  on their own line to be recognized as a block.
- Raw `<pre>` blocks are parsed by the `html_pre` block rule and re-rendered as
  the standard `.code-block`, so they share language detection, syntax
  highlighting, and the copy button. `flushPreBuffer` and `buildPreBlock` keep
  the rendering path identical to fenced blocks; `<pre>` at end of file is
  flushed instead of dropped.
- `html_pre` and `html_details` are registered with `block.ruler.before('code', ...)`,
  not `before('html_block', ...)`. The indented-code rule would otherwise claim
  lines indented by four spaces inside a `<pre>` block and split it apart.
- HTML block tags such as `<p align="center">`, `<h1 align="center">`, and
  nested `<a><img></a>` are supported. Inline styles, event attributes, and
  scriptable elements are removed by the sanitizer.
- Content may start on the same line as the opening `<pre>` tag, and HTML
  character references in `<pre>` are decoded before escaping so `&#34;` renders
  as a quote, matching CommonMark and GitHub. Other unsupported HTML is removed
  or unwrapped by the sanitizer.

## Verification

Before submitting code changes, run the checks relevant to the change:

```bash
go test ./...
go vet ./...
git diff --check
```

For frontend changes, also run:

```bash
cd frontend
npm run build
```

If a required tool is unavailable, report that limitation rather than changing
the build configuration to hide it.

## Commit Format

Use the existing Conventional Commit style with a Chinese description:

```text
feat(reader): 支持粘贴 Markdown 时创建独立临时标签页
feat(build): 支持 Linux 和 Windows 多架构构建
```

Use a focused scope such as `reader`, `markdown`, `ui`, or `build`. Keep a
commit focused on one logical change and do not include generated binaries,
`frontend/dist`, `node_modules`, or `build/bin`.
