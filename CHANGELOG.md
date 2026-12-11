# Changelog

All notable changes to taraengine will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.7.0] - 2026-12-11

### Added
- `qwen4:35b` joins the catalog: Qwen4-35B-A3B from ggml-org, Q4_K_M in three parts, with its projector (images) and
  its multi-token-prediction draft; tier 48, beside the tier's default, gemma4:31b. It runs on the b13145 runtime pin
  that came with 0.6.0.
- A catalog entry can name a model published as a split GGUF: `file` is part 1 and `parts` lists the others, each
  pinned by size and sha256 and named as llama.cpp's gguf-split names them. A pull fetches every part, `rm` removes
  them all, the model counts as pulled only with every part in place, and `taraengine list` shows their total size.
  A `registry.yaml` of your own that uses `parts` needs this release.

### Changed
- An entry of your own `registry.yaml` whose `file` is part 1 of a split GGUF (`<name>-00001-of-<count>.gguf`, a count
  of two or more) must now list its `parts`, so the engine pulls, counts and removes every part; until it does, the
  catalog is refused at start. A whole model written as one part (`-00001-of-00001`) stays a plain file.

## [0.6.1] - 2026-12-11

### Security
- Built with Go 1.27.5, which fixes five standard-library advisories govulncheck finds reachable: GO-2026-7037
  (`net/http`, `mime/multipart`: allocations when parsing media types) and GO-2026-7038 (`encoding/json`: memory
  held by unused decoding errors), both reachable from the API's request handling, and GO-2026-7049, GO-2026-7051
  and GO-2026-7052 (`net/http`: an HTTP/2 connection through an HTTPS proxy pooled under the target's authority,
  CPU use in IDNA processing, CPU use in `ReverseProxy` with many trailers).

## [0.6.0] - 2026-12-10

### Changed
- The pinned llama.cpp build is b13145 (from b11750): the first pin that can load Qwen4 GGUFs, which upstream added
  on 2026-12-03 (b11750 knows the qwen4exp architecture but not the qwen4 tokenizer, so it refuses the file; the
  dense Qwen4 layers and Qwen4's reasoning format came with the same upstream change). Upstream now builds CUDA 13
  with toolkit 13.5, so the CUDA 13 build and its runtime bundle are the 13.5 ones; a driver of 580 or newer still
  selects them. The service fetches the new build on its first start and removes b11750; a daemon run by hand needs
  `taraengine runtime update`.

## [0.5.1] - 2026-11-20

### Security
- Built with Go 1.27.4, whose `net/http` fixes the HTTP/1 server crash of GO-2026-6859 (a `MaxBytesReader` header
  race).

## [0.5.0] - 2026-10-21

### Added
- A model's `origin` in `GET /api/models` and `taraengine list`: `catalog` for an entry equal to the embedded
  catalog's, `registry` for one the data directory's `registry.yaml` holds and the catalog does not, or holds
  differently, `import` for an `hf://` or local import. An override copied from this version's catalog keeps every
  copied entry at `catalog`, the note aside; a copy of an older catalog reads `registry` for every entry this
  version changed.
- An import names what it runs: `GET /api/models` carries its `source` (the repository and file of an `hf://`
  import, the link of a local one, and the file's sha256 as the pull verified or computed it) and its
  `quantization`, read from the file type in the GGUF header at the pull. A local import is hashed once before it is
  linked. An import pulled by an earlier version shows neither until it is pulled again.

### Changed
- llama-server runs one slot (`parallel = 1` in the engine's global preset): the engine serves one request at a
  time, and the memory of a loaded model is the single-user figure, smaller than the automatic count's by the
  per-sequence state the other slots held (the boards measure it per model). `preset_global: {parallel: "-1"}`
  brings the automatic count back, several slots over one shared cache.
- Catalog notes carry no board numbers; the boards do.

## [0.4.1] - 2026-10-21

### Security
- Built with Go 1.27.3, whose `crypto/x509` distrusts the compromised intermediate certificates of GO-2026-6809.

## [0.4.0] - 2026-10-20

### Added
- A catalog entry can carry a DFlash drafter (`dflash`), served with `spec-type = draft-dflash`, beside the
  multi-token-prediction kind (`mtp`); an entry takes one of the two. A projector or a draft can come from a
  repository of its own (`hf_repo` on the sibling): it is pulled, listed and removed under that repository, and
  `pinregistry` pins it there.

### Changed
- The pinned llama.cpp build is b11750 (from b11514): the first pin that can run NVIDIA's Nemotron 3.5 Bolt
  74B-A9B and its LiLiCorr drafter, both merged upstream on 2026-10-15. The service fetches the new build on its first
  start and removes b11514; a daemon run by hand needs `taraengine runtime update`.
- The preset keys `draft-max` and `draft-min`, which llama-server removed, are `spec-draft-n-max` and
  `spec-draft-n-min`; a catalog that still carries an old one is refused with its new name. `spec-draft-p-min` joins
  them, with `draft-p-min` kept as the alias it still is, and the drafter's offload is tunable with `spec-draft-ngl`
  (`ngld`, `gpu-layers-draft` and `n-gpu-layers-draft` are its aliases). No catalog entry used any of them.

## [0.3.1] - 2026-10-15

### Changed
- The 48 GB tier's default is gemma4:31b: it led qwen3.6:35b on every taracode board since taracode 3.1, by five
  tasks on the board of 2026-10-15 (30 against 25 of 33 tasks). `doctor` recommends it on a 48 GB machine, and
  `GET /api/models` and the README's catalog table mark it. qwen3.6:35b stays in the catalog: 2.4x faster on that
  board and the lighter load there (22.4 GiB against 24.8 GiB at the default window), which counts on a 24 GB card
  or a host without a GPU, since the tier reads the host's RAM alone.

## [0.3.0] - 2026-10-14

### Added
- `taraengine service install | uninstall | start | stop | restart | status` runs taraengine as a service: a LaunchAgent
  of the user on macOS, a systemd system service under its own `taraengine` user on Linux. A stop is remembered until
  a start, and `service status` ends with 3 when the service does not run.
- `serve --service`, which the service definitions run: the daemon fetches the llama.cpp build its binary pins when
  the build is missing, checked against the embedded lock before anything is unpacked, and tries again after 10, 30
  and 60 seconds, then every five minutes; it removes the builds it no longer pins, and keeps stderr to warnings and
  errors.
- `taraengine update` brings taraengine to the latest release through the channel it came from: Homebrew, a deb or rpm
  package, or the binary in place. `--check` only reports. It looks the release up only when it is run.
- The commands that talk to the engine wait for one that is starting, and on macOS the first of them starts the
  installed agent.
- `install.sh`, attached to every release and listed in `checksums.txt`, installs the binary and the service in one
  command. On Linux it first installs the OpenMP library that llama.cpp needs (`libgomp1` or `libgomp`) with the
  system's package manager when the loader cannot find it. It installs a release from v0.3.0 on for the service, and it
  refuses a directory that the Linux service cannot reach.
- The Homebrew cask `tara-vision/taracode/taraengine`, for Apple Silicon Macs.
- The deb and rpm packages install, upgrade and remove the system service, and they depend on the OpenMP library that
  llama.cpp needs: the deb on `libgomp1`, the rpm on `libgomp.so.1` itself, which every rpm family provides.

### Changed
- `serve` answers from the moment it binds: `GET /api/health` says `starting` and `GET /api/version` answers as it
  always does, while every other route answers 503 with `Retry-After` until the daemon is ready.
- `pkg/api`: `Health.Status` can be `starting`; `HealthOK`, `HealthDegraded` and `HealthStarting` name the values.
- `taraengine doctor` reports the runtime the daemon runs when a daemon answers, and it reports an engine that is
  starting without waiting for it.
- A llama-server that ends before it answers is reported with the last line it wrote, such as a library that the
  loader could not find.
- A pull gives its model's name back before its last event, so a command right after it never meets the pull as
  running.
- `taraengine service install` on Linux refuses a binary under `/home`, `/root`, `/run/user`, `/tmp` or `/var/tmp`, or
  a link into one of them, which the unit hides from the engine.
- The macOS binary is signed with the Developer ID of Tara Vision, LLC and notarized by Apple.

## [0.2.0] - 2026-10-13

### Added
- `GET /api/loaded` gives each model a `status`, `loaded` or `sleeping`, and `taraengine ps` shows it in a STATUS
  column; `taraengine load` and `taraengine doctor` say when a model sleeps.
- An import from `hf://` or a local path takes its native context window from the file's header when it is pulled,
  and its default window is no larger; imports pulled by 0.1.0 get theirs when the daemon starts.
- An import keeps the capabilities it showed while it ran, across unloads and restarts.
- `pkg/client`: `Error.NotJSON` marks a refusal whose body is not the engine's error JSON; such a body is shown as
  one line of at most 300 bytes.

### Changed
- The memory figure and the capabilities of a running model are recorded whoever started it: a model that a `/v1`
  request brings up gets them from a later read of the model list. Reading a model's properties never makes
  llama-server load it.
- `POST /api/load` answers at once for a model that sleeps at the requested window, and waits for a model that is
  still loading instead of refusing the load.
- The end of llama-server's log that `GET /api/models/{name}` carries keeps line breaks and tabs and drops every other
  control character.
- A pre-release tag such as `v0.2.0-rc.1` is released with the `[Unreleased]` section of this file as its notes,
  unless it has a section of its own.
- The catalog runs a q8_0 KV cache (`cache-type-k` and `cache-type-v`) for gemma4:e4b, glm-4.7-flash, qwen3.6:27b,
  qwen3.8:27b and qwen3.6:35b, which holds less memory at the same window; the README's catalog table names each
  model's KV cache. A key set in `preset_global` wins over a catalog model's own preset for that key, and with
  flash attention turned off there a catalog model keeps an f16 V cache, which llama.cpp quantizes only with it.

## [0.1.0] - 2026-10-09

### Added
- `taraengine serve`: supervises one llama-server (upstream build b11514, pinned and checksum-verified) in
  router mode and serves the control API on 127.0.0.1:8272 with an OpenAI-compatible `/v1`.
- `taraengine runtime install | update | status`: the pinned build per platform, CUDA 12.8 or 13.4 by driver,
  the CPU build as the fallback, Metal on Apple Silicon.
- `taraengine pull | list | ps | load | unload | rm | doctor`: a curated registry of eight models pinned to
  Hugging Face artifacts with their projector and draft siblings, plus `hf://` and local escape hatches.
- Measured GPU memory per loaded model on NVIDIA, estimated resident memory on macOS.
- `.deb` and `.rpm` packages that install the binary under `/usr/bin` and carry LICENSE and NOTICE.

### Security
- The API refuses web pages of other origins: only pages served from localhost, 127.0.0.1 or [::1] and the
  `allowed_origins` of the configuration may use it. The daemon answers preflights itself, removes the CORS headers of
  llama-server, and requires `application/json` on every POST under `/api` and `/v1`.
- The supervised llama-server runs with an allowlisted environment, without the API key and the Hugging Face token,
  and with an empty download cache, so it serves only the models of the catalog.
- A key in the configuration file that this version does not know is an error that names the key.
- Release workflows pin every action to a commit; CodeQL, Dependabot and `goreleaser check` run in CI.
