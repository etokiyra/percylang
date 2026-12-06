# The one-line installer

> **PROPOSED, prototyped, not released.**
>
> The landing page and script exist at <https://kiyra.dev/install/> and
> `install.sh`. The hosted release channel is deliberately unpublished until the
> offline toolchain is complete. This document records the design the prototype
> follows and what remains before it can be the primary install path.
>
> Date: 2026-12-06. Starting commit: `7218822`.

## 1. The target

```sh
curl -fsSL https://kiyra.dev/install.sh | sh
```

One command installs `purr`, its standard library, and a working `PATH` on a
machine with no Go, no C compiler, and no package manager. Nothing is written
outside the user's home directory and no `sudo` is involved.

The shape of the command is fixed from the start so that the first published
release does not change the instructions on the website.

## 2. Scope

In scope for the prototype:

- host detection and an honest refusal on unsupported targets;
- a static-ELF toolchain artifact with `bin/purr` and `lib/percy/std`;
- HTTPS download, SHA-256 verification, staging, and an atomic swap;
- `~/.percy/env` with `PATH` and `PERCY_STD_ROOT`;
- idempotent shell-profile integration and a documented uninstall;
- a development mode that installs a checkout's native seed.

Out of scope until independence: hosting signed releases, AArch64 artifacts,
Windows and macOS, package-manager wrappers, auto-update, and a language server
component. `purr self update` remains the in-toolchain seed updater.

## 3. Layout

```text
~/.percy/
├── bin/purr                 # static ELF, written by the native backend
├── lib/percy/std/...        # the MIT standard library sources
└── env                      # PATH + PERCY_STD_ROOT for one shell
```

The hosted channel mirrors that tree:

```text
https://kiyra.dev/percy/latest/SHA256SUMS
https://kiyra.dev/percy/latest/percy-latest-linux-amd64.tar.gz
```

A versioned channel (`v0.1.0`, and later `1.0`) uses the same layout with the
channel name substituted. `latest` is a stable URL, not a redirect: publishing a
release replaces the two files, and clients re-fetch the manifest every time.

The archive is a plain gzipped tar with the tree above at its root. It contains
no installer and no build step; installing is unpacking a working compiler.

## 4. Why `~/.percy` and an env file

The compiler discovers the standard library through `PERCY_STD_ROOT`, the nearest
`std` ancestor of the compiled file, the compiler's directory, and the per-user
locations (`$HOME/.local/lib/percy/std` among them). A prefix chosen freely by
the user cannot rely on any of those, so the installer writes `~/.percy/env`:

```sh
case ":$PATH:" in
*":/home/you/.percy/bin:"*) ;;
*) export PATH='/home/you/.percy/bin':"$PATH" ;;
esac
export PERCY_STD_ROOT='/home/you/.percy/lib/percy/std'
```

The file is the single source of truth for the installation. Moving the tree is
supported by editing it (or reinstalling); shell profiles never contain the
paths themselves, only a source line.

`--prefix` changes the location, and `PERCY_HOME` sets the default. The installer
refuses `/` and converts relative paths against the current directory.

## 5. PATH integration

The installer appends an idempotent block to the profiles that exist:

```sh
# >>> percy initialize >>>
. "/home/you/.percy/env"
# <<< percy initialize <<<
```

- `~/.profile` is always touched (created if necessary).
- `~/.bashrc` and `~/.zshrc` are touched only when they already exist.
- Fish is not modified; the page tells fish users to run
  `fish_add_path ~/.percy/bin` and export `PERCY_STD_ROOT`.
- A second run detects the marker and changes nothing.
- `--no-modify-path` skips this step and prints the exact command to run.

## 6. Verification and trust

The prototype installs only over HTTPS (`--proto '=https' --tlsv1.2`) and only
after checking the archive's SHA-256 against the channel's `SHA256SUMS`. The
checksum protects against a truncated or corrupted download; it does not by
itself authenticate the publisher. TLS to `kiyra.dev` is the current trust
anchor. A future release should sign `SHA256SUMS` (minisign or an Ed25519 key
checked into the repository) and have the installer verify that signature, so a
mirror cannot substitute a manifest.

The install is atomic:

1. download and verify into a private temporary directory;
2. unpack and confirm `bin/purr` is executable and `lib/percy/std` exists;
3. copy into `<prefix>.installing.<pid>`;
4. move the old tree to `<prefix>.previous.<pid>`, move the new tree into place,
   and restore the old tree if the move fails;
5. remove the previous tree only after the swap succeeds.

Finally the installer runs `purr help` through the installed binary with the new
`PERCY_STD_ROOT`. A failure stops the install loudly instead of reporting
success. Unlike `tools/install.sh`, it does not rebuild the compiler as a
bootstrap check; that is a development verification, not an install step.

## 7. Pre-release source mode

Until a hosted channel exists, `PERCY_INSTALL_SOURCE` points at a checkout:

```sh
curl -fsSL https://kiyra.dev/install.sh | PERCY_INSTALL_SOURCE="$PWD" sh
```

That mode requires `bootstrap/seeds/linux_amd64/purr_seed` and `std/`, copies
them into the same layout, and runs the same staging, env, PATH, and smoke-test
path. It is the mode the landing page documents today and the one used to test
the prototype.

If a hosted download fails, the message names the pre-release state and points
at `PERCY_INSTALL_SOURCE`; it never falls back to an unverified download.

## 8. Failure modes

| Situation | Behavior |
| --- | --- |
| non-Linux or non-x86-64 | stops before downloading; names the supported target |
| missing `curl`, `tar`, `sha256sum`/`shasum` | stops and names the missing command |
| channel not published | explains the pre-release state and source mode |
| checksum mismatch | deletes the temporary tree, install fails |
| archive without `bin/purr` or `lib/percy/std` | install fails before touching `~/.percy` |
| installed binary does not start | install fails, previous tree is still in place |
| shell profile unwritable | install fails after reporting the exact block to add |
| `--dry-run` | downloads, verifies, unpacks, and stops before the swap |

## 9. Testing

The prototype is tested with a throwaway `HOME`:

```sh
HOME=$(mktemp -d) PERCY_INSTALL_SOURCE="$PWD" sh install.sh --no-modify-path
HOME=... sh -c '. "$HOME/.percy/env"; purr new demo && cd demo && purr run'
```

Checks that matter:

- dry run leaves no install;
- a second run with PATH enabled keeps exactly one marker per profile;
- the env file exports a working `PATH` and `PERCY_STD_ROOT`;
- a program importing `std/string.pcy` compiles and runs from the installed
  tree with no other environment;
- installing over an existing tree replaces it and removes the staged tree;
- the hosted path fails with the pre-release message when the channel is absent.

Once the first artifact is published, the same script should install it
unchanged; the only new step is the website build copying the archive into
`percy/<channel>/`.

## 10. What must be true before this becomes the primary install path

1. The hosted artifact is produced from a clean checkout by the native seed and
   its digest is recorded in the manifest automatically.
2. `tools/verify.sh` passes from the installed tree on a machine with no Go and
   no C compiler, not just from the repository.
3. The platform matrix has at least one honest sentence per platform, and the
   installer's refusal list matches it.
4. The release channel is versioned and either signed or served from a host the
   project controls end to end.
5. The offline language gaps are closed; until then the website says
   "pre-release" and the checkout installer remains the supported development
   path.

None of these block keeping the prototype in the repository now: it is small,
it exercises the real layout, and it makes the eventual release a packaging
task rather than a design task.
