# pr-preflight ci: ghostty

1 job runs lint or test commands on pull requests. 1 steps would run in Docker with `check --run`; 4 can't run locally.

## test.yml / test-gtk

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: runs-on uses ${{ matrix.x11 == 'true' && matrix.wayland == 'true' && 'namespace-profile-ghostty-md' || 'namespace-profile-ghostty-sm' }}; assumed Linux.
Note: matrix: only the first combination (wayland=true, x11=true).

1. not run (GitHub action; runs only on GitHub): `namespacelabs/nscloud-cache-action` (test.yml:2566)
2. not run (GitHub action; runs only on GitHub): `cachix/install-nix-action` (test.yml:2574)
3. not run (GitHub action; runs only on GitHub): `cachix/cachix-action` (test.yml:2581)
4. not run (local action; composite actions aren't run): `./.github/actions/nix-develop-prefetch` (test.yml:2586)
5. test: `nix develop -c \` (+5 lines) (test.yml:2592)

## Jobs that can't run locally

- nix.yml / required (nix.yml:9): runs on namespace-profile-ghostty-sm
- nix.yml / check-zig-cache-hash (nix.yml:34): runs on namespace-profile-ghostty-sm
- test.yml / required (test.yml:85): runs on namespace-profile-ghostty-xsm
- test.yml / test-lib-vt-install-windows (test.yml:453): runs on namespace-profile-ghostty-windows
- test.yml / build-examples-swift (test.yml:533): runs on namespace-profile-ghostty-macos-golden
- test.yml / build-cmake (test.yml:587): runs on namespace-profile-ghostty-sm
- test.yml / test-lib-vt-pkgconfig (test.yml:634): runs on namespace-profile-ghostty-sm
- test.yml / build-libghostty-vt-wasm (test.yml:1022): runs on namespace-profile-ghostty-sm
- test.yml / build-libghostty-vt-features (test.yml:1131): runs on namespace-profile-ghostty-sm
- test.yml / build-libghostty-vt-docs (test.yml:1205): runs on namespace-profile-ghostty-xsm
- test.yml / abi-check (test.yml:1248): runs on namespace-profile-ghostty-sm
- test.yml / build-libghostty-vt-macos (test.yml:1322): runs on namespace-profile-ghostty-macos-golden
- test.yml / build-libghostty-vt-windows (test.yml:1486): runs on namespace-profile-ghostty-windows
- test.yml / build-linux (test.yml:1560): runs on namespace-profile-ghostty-md-arm64
- test.yml / build-nix-ghostty (test.yml:1633): runs on namespace-profile-ghostty-md
- test.yml / build-nix-lib-vt (test.yml:1687): runs on namespace-profile-ghostty-md
- test.yml / test-dist (test.yml:1794): runs on namespace-profile-ghostty-md
- test.yml / build-dist-lib-vt (test.yml:1833): runs on namespace-profile-ghostty-md
- test.yml / build-macos-freetype (test.yml:2068): runs on namespace-profile-ghostty-macos-golden
- test.yml / build-gate (test.yml:2121): runs on namespace-profile-ghostty-md
- test.yml / test (test.yml:2158): runs on namespace-profile-ghostty-md
- test.yml / test-lib-vt (test.yml:2222): runs on namespace-profile-ghostty-md
- test.yml / test-lib-vt-offline (test.yml:2270): runs on namespace-profile-ghostty-md
- test.yml / test-lib-vt-freebsd (test.yml:2333): runs on namespace-profile-ghostty-md
- test.yml / test-esctest (test.yml:2450): runs on namespace-profile-ghostty-sm
- test.yml / test-simd (test.yml:2610): runs on namespace-profile-ghostty-md
- test.yml / test-sentry-linux (test.yml:2653): runs on namespace-profile-ghostty-sm
- test.yml / test-macos (test.yml:2695): runs on namespace-profile-ghostty-macos-golden
- test.yml / test-i18n (test.yml:2738): runs on namespace-profile-ghostty-sm
- test.yml / test-fuzz-libghostty (test.yml:2780): runs on namespace-profile-ghostty-sm
- test.yml / zig-fmt (test.yml:2824): runs on namespace-profile-ghostty-xsm
- test.yml / pinact (test.yml:2860): runs on namespace-profile-ghostty-xsm
- test.yml / prettier (test.yml:2901): runs on namespace-profile-ghostty-xsm
- test.yml / swiftlint (test.yml:2937): runs on namespace-profile-ghostty-macos-golden
- test.yml / alejandra (test.yml:2974): runs on namespace-profile-ghostty-xsm
- test.yml / typos (test.yml:3010): runs on namespace-profile-ghostty-xsm
- test.yml / shellcheck (test.yml:3046): runs on namespace-profile-ghostty-xsm
- test.yml / translations (test.yml:3087): runs on namespace-profile-ghostty-xsm
- test.yml / blueprint-compiler (test.yml:3123): runs on namespace-profile-ghostty-xsm
- test.yml / test-pkg-linux (test.yml:3161): runs on namespace-profile-ghostty-sm
- test.yml / valgrind (test.yml:3238): runs on namespace-profile-ghostty-lg
