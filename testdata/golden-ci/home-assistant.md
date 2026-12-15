# pr-preflight ci: home-assistant

22 jobs run lint or test commands on pull requests. 67 steps would run in Docker with `check --run`; 29 can't run locally.

## actions-lock.yml / verify

Image `buildpack-deps:bookworm`, from no setup action found; generic image.

1. lint: `if grep -rnE 'uses:\s*[^ #]+@(main|master|dev)\b' .github/workflows .github/actions; then` (+3 lines) (actions-lock.yml:39)

## agentic-workflows-lock.yml / verify

Image `buildpack-deps:bookworm`, from no setup action found; generic image.

1. setup: `versions=$(grep -ho '"compiler_version":"v[0-9.]*"' .github/workflows/*.lock.yml | cut -d'"' -f4 | sort -u)` (+5 lines) (agentic-workflows-lock.yml:46)
   - env GH_TOKEN not set (it uses ${{ github.token }})
2. build: `gh aw compile --purge` (agentic-workflows-lock.yml:57)
   - env GH_TOKEN not set (it uses ${{ github.token }})
3. lint: `if [ -n "$(git status --porcelain)" ]; then` (+5 lines) (agentic-workflows-lock.yml:62)

## ci.yaml / info

Image `buildpack-deps:bookworm`, from no setup action found; generic image.

1. other: `echo "key=venv-${CACHE_VERSION}-${HA_SHORT_VERSION}-${HASH_REQUIREMENTS_TEST}-${HASH_REQUIREMENTS}-${HASH_REQUIREMENTS_ALL}-${HASH_PACKAGE_CONSTRAINTS}-${HASH_GEN_REQUIREMENTS}-${HASH_EDITABLE_PACKAGES}" >> $GITHUB_OUTPUT` (+2 lines) (ci.yaml:116)
   - env HASH_EDITABLE_PACKAGES not set (it uses ${{ hashFiles('pyproject.toml', 'packages/hassfest/pyproject.toml', 'packages/hassfest/setup.py', '.github/actions/restore-or-build-venv/action.yml') }})
   - env HASH_GEN_REQUIREMENTS not set (it uses ${{ hashFiles('script/gen_requirements_all.py') }})
   - env HASH_PACKAGE_CONSTRAINTS not set (it uses ${{ hashFiles('homeassistant/package_constraints.txt') }})
   - env HASH_REQUIREMENTS not set (it uses ${{ hashFiles('requirements.txt') }})
   - env HASH_REQUIREMENTS_ALL not set (it uses ${{ hashFiles('requirements_all.txt') }})
   - env HASH_REQUIREMENTS_TEST not set (it uses ${{ hashFiles('requirements_test.txt', 'requirements_test_pre_commit.txt', 'packages/pytest-homeassistant/pyproject.toml') }})
2. not run (GitHub action; runs only on GitHub): `dorny/paths-filter` (ci.yaml:129)
3. other: `python3 -m script.gen_integration_paths` (+2 lines) (ci.yaml:134)
4. not run (GitHub action; runs only on GitHub): `dorny/paths-filter` (ci.yaml:139)
5. test: `integrations_glob=""` (+106 lines) (ci.yaml:144)
   - env CORE_ANY not set (it uses ${{ steps.core.outputs.any }})
   - env HAS_CI_FULL_RUN_LABEL not set (it uses ${{ contains(github.event.pull_request.labels.*.name, 'ci-full-run') }})
   - env HAS_CI_SKIP_COVERAGE_LABEL not set (it uses ${{ contains(github.event.pull_request.labels.*.name, 'ci-skip-coverage') }})
   - env INPUT_AUDIT_LICENSES_ONLY not set (it uses ${{ github.event.inputs.audit-licenses-only }})
   - env INPUT_FULL not set (it uses ${{ github.event.inputs.full }})
   - env INPUT_LINT_ONLY not set (it uses ${{ github.event.inputs.lint-only }})
   - env INPUT_MYPY_ONLY not set (it uses ${{ github.event.inputs.mypy-only }})
   - env INPUT_PYLINT_ONLY not set (it uses ${{ github.event.inputs.pylint-only }})
   - env INPUT_SKIP_COVERAGE not set (it uses ${{ github.event.inputs.skip-coverage }})
   - env INTEGRATION_CHANGES not set (it uses ${{ steps.integrations.outputs.changes }})
   - env REPO_FULL_NAME not set (it uses ${{ github.event.repository.full_name }})

## ci.yaml / lint-hadolint

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: matrix: only the first combination (file=Dockerfile).
Note: job condition `github.event.inputs.pylint-only != 'true'
&& github.event.inputs.mypy-only != 'true'
&& github.event.inputs.audit-licenses-only != 'true'` can't be checked locally; assumed true.

1. lint: `echo "::add-matcher::.github/workflows/matchers/hadolint.json"` (ci.yaml:325)
2. not run (GitHub action; runs only on GitHub): `hadolint/hadolint-action` (ci.yaml:328)

## ci.yaml / base

Image `buildpack-deps:bookworm`, from no setup action found; generic image.

1. not run (GitHub action; runs only on GitHub): `$/.github/actions/restore-or-build-venv` (ci.yaml:349)
2. setup: `. venv/bin/activate` (+2 lines) (ci.yaml:359)
3. other: `rm pip_freeze.txt` (ci.yaml:370)
4. lint: `./script/check_dirty` (ci.yaml:372)

## ci.yaml / hassfest

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `github.event.inputs.pylint-only != 'true'
&& github.event.inputs.mypy-only != 'true'
&& github.event.inputs.audit-licenses-only != 'true'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `$/.github/actions/cache-apt-packages` (ci.yaml:393)
2. not run (GitHub action; runs only on GitHub): `$/.github/actions/restore-or-build-venv` (ci.yaml:399)
3. test: `. venv/bin/activate` (+1 lines) (ci.yaml:408)

## ci.yaml / build-pylint-package

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `github.event.inputs.mypy-only != 'true'
&& github.event.inputs.audit-licenses-only != 'true'
&& needs.info.outputs.test_full_suite == 'true'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `$/.github/actions/setup-uv-python` (ci.yaml:464)
2. lint: `uv build packages/pylint-homeassistant --out-dir dist` (ci.yaml:469)
3. setup: `uv venv "${RUNNER_TEMP}/package-venv"` (+1 lines) (ci.yaml:471)
4. lint: `"${RUNNER_TEMP}/package-venv/bin/pylint" \` (+1 lines) in `/tmp` (ci.yaml:475)

## ci.yaml / gen-recorder-db-versions

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `github.event_name == 'push' && github.ref == 'refs/heads/dev'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `$/.github/actions/setup-uv-python` (ci.yaml:497)
2. lint: `uv run --no-project python -m script.gen_recorder_db_versions validate` (ci.yaml:503)

## ci.yaml / audit-licenses

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `(github.event.inputs.pylint-only != 'true'
  && github.event.inputs.mypy-only != 'true'
  || github.event.inputs.audit-licenses-only == 'true')
&& needs.info.outputs.requirements == 'true'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `$/.github/actions/restore-or-build-venv` (ci.yaml:552)
2. other: `. venv/bin/activate` (+1 lines) (ci.yaml:561)
   - env PYTHON_VERSION not set (it uses ${{ matrix.python-version }})
3. lint: `. venv/bin/activate` (+1 lines) (ci.yaml:572)
   - env PYTHON_VERSION not set (it uses ${{ matrix.python-version }})

## ci.yaml / pylint

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `github.event.inputs.mypy-only != 'true'
&& github.event.inputs.audit-licenses-only != 'true'
|| github.event.inputs.pylint-only == 'true'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `$/.github/actions/restore-or-build-venv` (ci.yaml:597)
2. lint: `echo "::add-matcher::.github/workflows/matchers/pylint.json"` (ci.yaml:606)
3. lint: `. venv/bin/activate` (+2 lines) (ci.yaml:609)
   - condition `needs.info.outputs.test_full_suite == 'true'` can't be checked locally; assumed true
4. lint: `. venv/bin/activate` (+2 lines) (ci.yaml:615)
   - condition `needs.info.outputs.test_full_suite == 'false'` can't be checked locally; assumed true
   - env INTEGRATIONS_GLOB not set (it uses ${{ needs.info.outputs.integrations_glob }})

## ci.yaml / pylint-tests

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `(github.event.inputs.mypy-only != 'true'
  && github.event.inputs.audit-licenses-only != 'true'
  || github.event.inputs.pylint-only == 'true')
&& (needs.info.outputs.tests_glob || needs.info.outputs.test_full_suite == 'true')` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `$/.github/actions/restore-or-build-venv` (ci.yaml:644)
2. lint: `echo "::add-matcher::.github/workflows/matchers/pylint.json"` (ci.yaml:653)
3. lint: `. venv/bin/activate` (+2 lines) (ci.yaml:656)
   - condition `needs.info.outputs.test_full_suite == 'true'` can't be checked locally; assumed true
4. lint: `. venv/bin/activate` (+2 lines) (ci.yaml:662)
   - condition `needs.info.outputs.test_full_suite == 'false'` can't be checked locally; assumed true
   - env TESTS_GLOB not set (it uses ${{ needs.info.outputs.tests_glob }})

## ci.yaml / mypy

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `github.event.inputs.pylint-only != 'true'
&& github.event.inputs.audit-licenses-only != 'true'
|| github.event.inputs.mypy-only == 'true'` can't be checked locally; assumed true.

1. lint: `mypy_version=$(cat requirements_test.txt | grep 'mypy.*=' | cut -d '=' -f 3)` (+2 lines) (ci.yaml:689)
2. not run (GitHub action; runs only on GitHub): `$/.github/actions/restore-or-build-venv` (ci.yaml:695)
3. lint: `echo "::add-matcher::.github/workflows/matchers/mypy.json"` (ci.yaml:715)
4. lint: `. venv/bin/activate` (+2 lines) (ci.yaml:718)
   - condition `needs.info.outputs.test_full_suite == 'true'` can't be checked locally; assumed true
5. lint: `. venv/bin/activate` (+2 lines) (ci.yaml:724)
   - condition `needs.info.outputs.test_full_suite == 'false'` can't be checked locally; assumed true
   - env INTEGRATIONS_GLOB not set (it uses ${{ needs.info.outputs.integrations_glob }})

## ci.yaml / build-hassfest-package

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `github.event.inputs.pylint-only != 'true'
&& github.event.inputs.mypy-only != 'true'
&& github.event.inputs.audit-licenses-only != 'true'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `$/.github/actions/setup-uv-python` (ci.yaml:792)
2. build: `uv build packages/hassfest --out-dir dist/hassfest` (ci.yaml:797)
3. setup: `uv venv "${RUNNER_TEMP}/hassfest-venv"` (+2 lines) (ci.yaml:799)
4. test: `"${RUNNER_TEMP}/hassfest-venv/bin/python" \` (+1 lines) in `/tmp` (ci.yaml:804)

## ci.yaml / build-pytest-package

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `github.event.inputs.pylint-only != 'true'
&& github.event.inputs.mypy-only != 'true'
&& github.event.inputs.audit-licenses-only != 'true'
&& needs.info.outputs.test_full_suite == 'true'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `$/.github/actions/setup-uv-python` (ci.yaml:827)
2. test: `uv build packages/pytest-homeassistant --out-dir dist` (ci.yaml:832)
3. test: `uv venv "${RUNNER_TEMP}/pytest-package-venv"` (+2 lines) (ci.yaml:834)
4. test: `"${RUNNER_TEMP}/pytest-package-venv/bin/pytest" \` (+2 lines) in `/tmp` (ci.yaml:839)
5. test: `for wheel in dist/*.whl; do` (+17 lines) (ci.yaml:845)

## ci.yaml / prepare-pytest-full

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `needs.info.outputs.lint_only != 'true'
&& needs.info.outputs.test_full_suite == 'true'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `$/.github/actions/cache-apt-packages` (ci.yaml:884)
2. not run (GitHub action; runs only on GitHub): `$/.github/actions/restore-or-build-venv` (ci.yaml:894)
3. test: `. venv/bin/activate` (+3 lines) (ci.yaml:919)
   - env TEST_GROUP_COUNT not set (it uses ${{ needs.info.outputs.test_group_count }})
4. test: `echo "hash=$(sha256sum pytest_test_counts.json | cut -d' ' -f1)" \` (+1 lines) (ci.yaml:927)

## ci.yaml / pytest-full

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `needs.info.outputs.lint_only != 'true'
&& needs.info.outputs.test_full_suite == 'true'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `$/.github/actions/cache-apt-packages` (ci.yaml:980)
2. not run (GitHub action; runs only on GitHub): `$/.github/actions/restore-or-build-venv` (ci.yaml:991)
3. other: `echo "::add-matcher::.github/workflows/matchers/python.json"` (ci.yaml:1000)
4. other: `. venv/bin/activate` (+1 lines) (ci.yaml:1007)
5. test: `. venv/bin/activate` (+29 lines) (ci.yaml:1011)
   - env PYTHON_VERSION not set (it uses ${{ matrix.python-version }})
   - env SKIP_COVERAGE not set (it uses ${{ needs.info.outputs.skip_coverage }})
   - env TEST_GROUP not set (it uses ${{ matrix.group }})
6. lint: `xmllint --format "junit.xml" > "junit.xml-tmp"` (+1 lines) (ci.yaml:1065)
   - condition `needs.info.outputs.skip_coverage != 'true'` can't be checked locally; assumed true
7. other: `rm pytest_buckets.txt` (ci.yaml:1077)
8. lint: `./script/check_dirty` (ci.yaml:1079)

## ci.yaml / pytest-mariadb

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: uses services (mariadb); they aren't started, so failures here are marked as possibly environment-caused.
Note: job condition `needs.info.outputs.lint_only != 'true'
&& needs.info.outputs.mariadb_groups != '[]'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `$/.github/actions/cache-apt-packages` (ci.yaml:1119)
2. not run (GitHub action; runs only on GitHub): `$/.github/actions/restore-or-build-venv` (ci.yaml:1131)
3. other: `echo "::add-matcher::.github/workflows/matchers/python.json"` (ci.yaml:1140)
4. setup: `. venv/bin/activate` (+1 lines) (ci.yaml:1143)
5. other: `. venv/bin/activate` (+1 lines) (ci.yaml:1147)
6. test: `. venv/bin/activate` (+26 lines) (ci.yaml:1151)
   - env MARIADB_GROUP not set (it uses ${{ matrix.mariadb-group }})
   - env PYTHON_VERSION not set (it uses ${{ matrix.python-version }})
   - env SKIP_COVERAGE not set (it uses ${{ needs.info.outputs.skip_coverage }})
7. lint: `xmllint --format "junit.xml" > "junit.xml-tmp"` (+1 lines) (ci.yaml:1205)
   - condition `needs.info.outputs.skip_coverage != 'true'` can't be checked locally; assumed true
8. lint: `./script/check_dirty` (ci.yaml:1218)

## ci.yaml / pytest-postgres

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: uses services (postgres); they aren't started, so failures here are marked as possibly environment-caused.
Note: job condition `needs.info.outputs.lint_only != 'true'
&& needs.info.outputs.postgresql_groups != '[]'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `$/.github/actions/cache-apt-packages` (ci.yaml:1261)
2. other: `sudo /usr/share/postgresql-common/pgdg/apt.postgresql.org.sh -y` (ci.yaml:1272)
3. not run (GitHub action; runs only on GitHub): `$/.github/actions/cache-apt-packages` (ci.yaml:1274)
4. not run (GitHub action; runs only on GitHub): `$/.github/actions/restore-or-build-venv` (ci.yaml:1280)
5. other: `echo "::add-matcher::.github/workflows/matchers/python.json"` (ci.yaml:1289)
6. setup: `. venv/bin/activate` (+1 lines) (ci.yaml:1292)
7. other: `. venv/bin/activate` (+1 lines) (ci.yaml:1296)
8. test: `. venv/bin/activate` (+26 lines) (ci.yaml:1300)
   - env POSTGRESQL_GROUP not set (it uses ${{ matrix.postgresql-group }})
   - env PYTHON_VERSION not set (it uses ${{ matrix.python-version }})
   - env SKIP_COVERAGE not set (it uses ${{ needs.info.outputs.skip_coverage }})
9. lint: `xmllint --format "junit.xml" > "junit.xml-tmp"` (+1 lines) (ci.yaml:1354)
   - condition `needs.info.outputs.skip_coverage != 'true'` can't be checked locally; assumed true
10. lint: `./script/check_dirty` (ci.yaml:1367)

## ci.yaml / pytest-sqlite

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `needs.info.outputs.lint_only != 'true'
&& needs.info.outputs.sqlite_groups != '[]'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `$/.github/actions/cache-apt-packages` (ci.yaml:1396)
2. not run (GitHub action; runs only on GitHub): `$/.github/actions/restore-or-build-venv` (ci.yaml:1407)
3. other: `echo "::add-matcher::.github/workflows/matchers/python.json"` (ci.yaml:1416)
4. other: `. venv/bin/activate` (+4 lines) (ci.yaml:1428)
   - env SQLITE_VERSION not set (it uses ${{ matrix.sqlite-group.version }})
   - env SQLITE_YEAR not set (it uses ${{ matrix.sqlite-group.year }})
5. other: `. venv/bin/activate` (+1 lines) (ci.yaml:1438)
6. test: `. venv/bin/activate` (+18 lines) (ci.yaml:1442)
   - env EXPECTED_SQLITE_VERSION not set (it uses ${{ matrix.sqlite-group.version }})
   - env PYTHON_VERSION not set (it uses ${{ matrix.python-version }})
7. lint: `./script/check_dirty` (ci.yaml:1480)

## ci.yaml / pytest-partial

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `needs.info.outputs.lint_only != 'true'
&& needs.info.outputs.tests_glob
&& needs.info.outputs.test_full_suite == 'false'` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `$/.github/actions/cache-apt-packages` (ci.yaml:1536)
2. not run (GitHub action; runs only on GitHub): `$/.github/actions/restore-or-build-venv` (ci.yaml:1547)
3. other: `echo "::add-matcher::.github/workflows/matchers/python.json"` (ci.yaml:1556)
4. test: `echo "::add-matcher::.github/workflows/matchers/pytest-slow.json"` (ci.yaml:1559)
5. other: `. venv/bin/activate` (+1 lines) (ci.yaml:1562)
6. test: `. venv/bin/activate` (+26 lines) (ci.yaml:1566)
   - env PYTHON_VERSION not set (it uses ${{ matrix.python-version }})
   - env SKIP_COVERAGE not set (it uses ${{ needs.info.outputs.skip_coverage }})
   - env TEST_GROUP not set (it uses ${{ matrix.group }})
7. lint: `xmllint --format "junit.xml" > "junit.xml-tmp"` (+1 lines) (ci.yaml:1620)
   - condition `needs.info.outputs.skip_coverage != 'true'` can't be checked locally; assumed true
8. lint: `./script/check_dirty` (ci.yaml:1632)

## ci.yaml / upload-test-results

Image `buildpack-deps:bookworm`, from no setup action found; generic image.
Note: job condition `(github.event_name != 'pull_request' || !github.event.pull_request.head.repo.fork)
&& needs.info.outputs.skip_coverage != 'true' && !cancelled()` can't be checked locally; assumed true.

1. not run (GitHub action; runs only on GitHub): `codecov/codecov-action` (ci.yaml:1684)

## zizmor.yml / gate

Image `buildpack-deps:bookworm`, from no setup action found; generic image.

1. not run (GitHub action; runs only on GitHub): `dorny/paths-filter` (zizmor.yml:34)

11 other PR jobs have no lint or test step and are left out.
