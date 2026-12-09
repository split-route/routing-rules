# CLAUDE.md

Rule-sets for proxy/VPN clients and ready-made configs, rebuilt daily from v2fly, DB-IP and public lists (currently Iran).
Go build pipeline, MkDocs site in English and Persian; rule-sets are published on the `release` branch, configs as GitHub release assets.

## Architecture

Data flows one way: `sources.yaml` → fetch (upstream base + our sources) → parse → overlay → safety checks → emit → `dist/`, `out/tree/`, `build/src/`, `docs/`.

| Path | Role |
|------|------|
| `sources.yaml` | Registry: `upstream` (dlc.dat, DB-IP), categories (each is a tag: `tag`, `base`, `minus`), our sources. Format documented at the top. |
| `data/` | Hand-maintained lists (allowlist, Iranian ad networks, DNS block-page IPs, private ranges) and `canaries.txt` (known answers). |
| `cmd/build` | Orchestration and all I/O. `upstream.go`: base data with last-known-good fallback, count floors, `overlay`. `tree.go`: the publish tree. `rules.go`: config rule order (`buildConfRules`, `ruleOrder`), canaries. `docs.go`: generated docs pages. |
| `cmd/verify` | Checks compiled `.srs` files against the canaries with sing-box. |
| `internal/fetch` | HTTP with ETag cache. |
| `internal/parse` | Upstream formats (hosts, domains, ABP, v2fly text, CIDR, JSON, DB-IP, `dlc.dat`/`geoip.dat`) → normalized `parse.Result`. |
| `internal/merge` | Dedup, allowlist, verdicts. |
| `internal/emit` | One file per output format (`singbox.go`, `v2ray.go`, `karing.go`, `formats.go`, …), text templates in `templates/`, doc-page locales in `locales/`. |
| `scripts/` | CI steps: install tools, compile `.srs`, check the `.dat` files, publish, release notes. |
| `docs/en`, `docs/fa` | MkDocs pages. `urls.md` and `sources.md` are generated and gitignored. |

Rules:

- `internal/*` packages are pure: bytes in, bytes out, no network or filesystem side effects (except `fetch`). I/O lives in `cmd/`.
- Dependencies point downward: `cmd` → `emit`/`merge` → `parse`. `internal` packages never import `cmd`.
- A tag is a geosite or geoip name. Our category merges into the upstream tag of the same name (or its `tag:`); upstream tags no category names are published untouched. The two namespaces (geosite, geoip) are separate.
- Rule order is the contract for the two kept configs (`shadowrocket.conf`, `karing.json`): early REJECT (DNS block pages) → private DIRECT → REJECT → PROXY → Iran DIRECT → final PROXY. `buildConfRules` in `cmd/build/rules.go` is the single source; `ruleOrder` mirrors it for the canaries.
- Outputs must be byte-deterministic (sorted, no timestamps). The `release` branch is pushed, and a release published, only when checksums change, so non-determinism means a push every day.
- Safety checks run before anything is written: upstream count floors (`minSiteTags`, `minIPTags`, `minIPRanges`), no empty lists, allowlist, canaries. A failing source or upstream file falls back to its last good copy; never weaken these checks to make a build pass.
- Our own prefixes are checked for over-broad blocks per category (`minBits`); upstream country data is not (it legitimately holds broad blocks).
- Outputs are never committed to `main`. The tree (`sing-box/`, `shadowrocket/`, `txt/`, `v2ray/`, `mikrotik/`, `adguard/`) is force-pushed as one orphan commit to the `release` branch (`scripts/publish-branch.sh`, only when its `SHA256SUMS` changes; it refuses a partial tree); that bot-only branch is the one force-push exception. Layout: `<format>/geosite|domain/…`, `<format>/geoip|ip/…`, see the script header. Only `shadowrocket.conf` and `karing.json` are release assets, and a new release is made only when they change.

### Adding an output format

1. Emitter in `internal/emit/<format>.go`, fed by the tag data (`World`), not by re-deriving rule order.
2. Render it in `treeFiles` (`cmd/build/tree.go`) and add its folder to `treeDirs`; a test in `cmd/build/tree_test.go` and one in `internal/emit`.
3. Add its folder to the header of `scripts/publish-branch.sh`; if the client has a CLI validator, add a check step to CI.
4. Docs: a row in `docs.go`, new strings in `internal/emit/locales/fa.json`, a page in both `docs/en` and `docs/fa` with a nav entry in `mkdocs.yml`, a row in the README outputs table.

## Code

- Go, stdlib first. A new dependency needs a reason the stdlib can't cover.
- Small functions with one job; name things after what they do in this domain (`ruleOrder`, `checkCanaries`), not generic names (`process`, `handle`).
- No speculative abstractions: no interfaces with one implementation, no config knobs nobody asked for.
- Errors: wrap with context (`fmt.Errorf("parse %s: %w", name, err)`); never swallow. A build that would publish bad data must fail.
- Comments explain why, not what. Doc comments on exported identifiers.
- Tests: table-driven, inputs in `testdata/`, no network. Every bug fix gets a test that fails without it.
- English only in code, comments, identifiers, commits and logs. Persian text lives only in `docs/fa/`, `*.fa.md.tmpl`, `internal/emit/locales/fa.json` and `docs/assets/check-i18n.js`.

## Verify before reporting done

```sh
gofmt -l . && go vet ./... && go test ./...
go run ./cmd/build                 # full build; needs network
scripts/compile-tree.sh && scripts/check-dat.sh out/tree && go run ./cmd/verify
mkdocs build --strict              # docs; deps pinned in requirements-docs.txt (use a venv)
```

`compile-tree.sh`, `check-dat.sh` and `cmd/verify` need sing-box and Xray (`scripts/install-tools.sh`); CI runs them.

## Docs

- `splitroute` lives in its own repo ([split-route/splitroute](https://github.com/split-route/splitroute)); only its docs page (`splitroute.md`) is here.

- Every page change goes into both `docs/en` and `docs/fa`. English is the source; Persian is rewritten naturally, not translated word by word.
- `mkdocs build --strict` must pass; anchors referenced from other pages must stay stable (use `{#id}` on Persian headings that are linked).
- Screenshots: `docs/assets/img/<client>-<step>.webp`, `cwebp -q 90 -m 6`, width = 2× the display width set on the page (`{ width="720" }` → 1440 px). Shared by both languages via `../assets/img/`.
- Deep links (`shadowrocket://…`) are fine as buttons; always keep the manual steps as a fallback.

## Persian style

Write the way Iranian users actually talk about these apps: short, conversational sentences, everyday tech words.

| Use | Not |
|-----|-----|
| کانفیگ | پیکربندی |
| تب | زبانه |
| لینک (URL) | نشانی، نشانی وب |
| لیست | فهرست |
| پیست کنید | بچسبانید |
| انگشتتان را چند لحظه روی … نگه دارید | لمس کنید و نگه دارید |
| فعال است (toggle) | روشن است |
| آپدیت | به‌روزرسانی، به‌روز |
| ایمپورت | وارد کردن (for import; «وارد کنید» stays for typing into a field) |
| دانلود / لود | بارگیری |
| تست نشده | آزموده نشده |
| نکته (admonition title) | یادداشت |
| است / شود / کنید | می‌باشد / گردد / نمایید |

Undecided, keep as they are for now: قوانین, مسیریابی, مسدود/مسدودسازی, مستقیم, دامنه.

- App UI labels stay in English and bold, exactly as the app shows them: **Use Config**, **Diversion Rules**.
- Technical terms stay in Latin script: rule-set, sing-box, DNS, IP, `.srs`, resolve.
- Persian plural on a Latin word: `rule-setها`; use the zero-width non-joiner (U+200C) where Persian spelling needs it (`می‌شود`, `لیست‌ها`).
- Persian digits in prose (`۱۲`, `۱٫۷`); Latin digits inside code, versions in code spans and URLs.
- Every `←` in a step path is followed by U+200F (RIGHT-TO-LEFT MARK): `**Config** ←‏ **Modules**`. Without it, adjacent English labels merge into one left-to-right run and the steps display in reverse order.
