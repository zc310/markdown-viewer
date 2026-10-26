# Build Directory

Wails 3 build metadata lives in `config.yml`; platform build and packaging tasks
are defined in the `Taskfile.*.yml` files. The Windows NSIS installer uses the
templates under `windows/installer/`.

Application metadata and `.md` / `.markdown` file associations are generated
from `config.yml`. Rebuild frontend service bindings with:

```bash
wails3 generate bindings
```

The main app icon source is `appicon.png`. Platform-specific icons and Windows
executable metadata are stored alongside the relevant platform build assets.
