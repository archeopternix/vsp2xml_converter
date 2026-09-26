# vsp2xml

Phase 1 of a small, extensible Go CLI for reading Corel VideoStudio 2023 `.VSP` projects.

Phase 1 parses the OLE/CFB `Contents` stream and writes a complete generic JSON document containing:

- VSP version and project duration,
- detected frame rate,
- source media path,
- source in, source out, and duration in frames,
- timeline positions,
- raw timing-field metadata,
- parser warnings.

The current parser targets the `V25.00` layout observed in the supplied Test1–Test3 projects. XML export, audio records, Enhanced-media replacement, and additional VSP layouts are planned for later phases.

## Requirements

- Go 1.27 or newer

## Usage

```bash
go run ./cmd/vsp2xml inspect ./Test1.VSP -o Test1.json
```

Or build a binary:

```bash
go build -o bin/vsp2xml ./cmd/vsp2xml
bin/vsp2xml inspect ./Test1.VSP -o Test1.json
```

Write JSON to stdout by omitting `-o`:

```bash
go run ./cmd/vsp2xml inspect ./Test1.VSP
```

## Layout

```text
cmd/vsp2xml/        CLI entry point
internal/cfb/       Minimal OLE/CFB reader
internal/project/   Versioned generic JSON model
internal/vsp/       VSP header and phase-one video parser
.vscode/            VS Code launch configuration
```

There is intentionally no test package or fixture package in this phase. The supplied VSP files can be used as manual inspection fixtures.

## License

MIT
