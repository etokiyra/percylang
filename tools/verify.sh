#!/bin/sh
# Go-free and C-free verification of the shipped toolchain.
#
# Usage: sh tools/verify.sh
#
# The script installs the toolchain from the checked-in native seed (or from an
# existing PURR_BOOTSTRAP/purr), then, using only that toolchain and basic shell
# utilities, builds and runs every top-level fixture and tests/modules, compares
# their output with the expected files, and checks that the compiler rebuilds
# itself reproducibly. No Go and no C compiler are involved.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

tmp="${TMPDIR:-/tmp}/percy-verify.$$"
prefix="$tmp/prefix"
work="$tmp/work"
mkdir -p "$work"
cleanup() {
    rm -rf "$tmp"
}
trap cleanup EXIT INT TERM HUP

install_log="$tmp/install.log"
if ! sh "$root/tools/install.sh" --prefix "$prefix" >"$install_log"; then
    echo "verify: toolchain installation failed" >&2
    cat "$install_log" >&2
    exit 1
fi
purr="$prefix/bin/purr"
if [ ! -x "$purr" ]; then
    echo "verify: installed compiler is missing" >&2
    exit 1
fi
if ! "$purr" --help >/dev/null 2>&1; then
    echo "verify: installed compiler does not run" >&2
    exit 1
fi

verify_case() {
    name="$1"
    source="$2"
    expected="$3"
    case_dir="$work/$name"
    mkdir -p "$case_dir"
    if ! "$purr" build "$source" -o "$case_dir/program" >/dev/null; then
        echo "FAIL $name: build failed" >&2
        exit 1
    fi
    if ! (cd "$case_dir" && ./program >stdout.txt 2>stderr.txt); then
        echo "FAIL $name: program exited nonzero" >&2
        cat "$case_dir/stderr.txt" >&2
        exit 1
    fi
    if [ -s "$case_dir/stderr.txt" ]; then
        echo "FAIL $name: program wrote to stderr" >&2
        cat "$case_dir/stderr.txt" >&2
        exit 1
    fi
    if ! cmp -s "$case_dir/stdout.txt" "$expected"; then
        echo "FAIL $name: output differs from ${expected##*/}" >&2
        exit 1
    fi
    echo "ok $name"
}

verified=0
for source in tests/*.pcy; do
    name=${source##*/}
    name=${name%.pcy}
    expected="tests/$name.expected"
    [ -f "$expected" ] || continue
    verify_case "$name" "$source" "$expected"
    verified=$((verified + 1))
done
if [ "$verified" -eq 0 ]; then
    echo "verify: no fixtures found" >&2
    exit 1
fi

verify_case "modules" "tests/modules/main.pcy" "tests/modules/main.expected"
verified=$((verified + 1))

checker_probe="$work/checker-probe"
if ! "$purr" build selfhost/check.pcy -o "$checker_probe" >/dev/null; then
    echo "FAIL checker corpus: building selfhost/check.pcy failed" >&2
    exit 1
fi
checker_cases=0
for source in tests/checker/*.pcy; do
    name=${source##*/}
    name=${name%.pcy}
    case "$name" in
    *.import) continue ;;
    esac
    case_dir="$work/checker-$name"
    mkdir -p "$case_dir"
    cp "$source" "$case_dir/input.txt"
    if [ -f "tests/checker/$name.import.pcy" ]; then
        cp "tests/checker/$name.import.pcy" "$case_dir/input2.txt"
    else
        : >"$case_dir/input2.txt"
    fi
    if ! (cd "$case_dir" && "$checker_probe" >stdout.txt 2>stderr.txt); then
        echo "FAIL checker/$name: the checker driver failed" >&2
        exit 1
    fi
    if [ -s "$case_dir/stderr.txt" ]; then
        echo "FAIL checker/$name: unexpected stderr" >&2
        exit 1
    fi
    if ! cmp -s "$case_dir/stdout.txt" "tests/checker/$name.expected"; then
        echo "FAIL checker/$name: output differs" >&2
        exit 1
    fi
    checker_cases=$((checker_cases + 1))
done
if [ "$checker_cases" -eq 0 ]; then
    echo "verify: no checker corpus cases found" >&2
    exit 1
fi
echo "ok checker corpus ($checker_cases cases)"

parser_probe="$work/parser-probe"
if ! "$purr" build selfhost/parse.pcy -o "$parser_probe" >/dev/null; then
    echo "FAIL parser corpus: building selfhost/parse.pcy failed" >&2
    exit 1
fi
parser_cases=0
for source in tests/parser/*.pcy; do
    name=${source##*/}
    name=${name%.pcy}
    case_dir="$work/parser-$name"
    mkdir -p "$case_dir"
    cp "$source" "$case_dir/input.txt"
    if ! (cd "$case_dir" && "$parser_probe" >stdout.txt 2>stderr.txt); then
        echo "FAIL parser/$name: the parser driver failed" >&2
        exit 1
    fi
    if [ -s "$case_dir/stderr.txt" ]; then
        echo "FAIL parser/$name: unexpected stderr" >&2
        exit 1
    fi
    if ! cmp -s "$case_dir/stdout.txt" "tests/parser/$name.expected"; then
        echo "FAIL parser/$name: output differs" >&2
        exit 1
    fi
    parser_cases=$((parser_cases + 1))
done
if [ "$parser_cases" -eq 0 ]; then
    echo "verify: no parser corpus cases found" >&2
    exit 1
fi
echo "ok parser corpus ($parser_cases cases)"

semantics_probe="$work/semantics-probe"
if ! "$purr" build selfhost/semantics.pcy -o "$semantics_probe" >/dev/null; then
    echo "FAIL semantics corpus: building selfhost/semantics.pcy failed" >&2
    exit 1
fi
semantics_cases=0
for source in tests/semantics/*.pcy; do
    name=${source##*/}
    name=${name%.pcy}
    case "$name" in
    *.import) continue ;;
    esac
    work_dir="$work/semantics-$name"
    mkdir -p "$work_dir"
    cp "$source" "$work_dir/input.txt"
    if [ -f "tests/semantics/$name.import.pcy" ]; then
        cp "tests/semantics/$name.import.pcy" "$work_dir/input2.txt"
    else
        : >"$work_dir/input2.txt"
    fi
    if ! (cd "$work_dir" && "$semantics_probe" >stdout.txt 2>stderr.txt); then
        echo "FAIL semantics/$name: the model driver failed" >&2
        exit 1
    fi
    if [ -s "$work_dir/stderr.txt" ]; then
        echo "FAIL semantics/$name: unexpected stderr" >&2
        exit 1
    fi
    if ! cmp -s "$work_dir/stdout.txt" "tests/semantics/$name.expected"; then
        echo "FAIL semantics/$name: model differs" >&2
        exit 1
    fi
    semantics_cases=$((semantics_cases + 1))
done
if [ "$semantics_cases" -eq 0 ]; then
    echo "verify: no semantics corpus cases found" >&2
    exit 1
fi
echo "ok semantics corpus ($semantics_cases cases)"

declarations_probe="$work/declarations-probe"
if ! "$purr" build selfhost/declarations.pcy -o "$declarations_probe" >/dev/null; then
    echo "FAIL declarations corpus: building selfhost/declarations.pcy failed" >&2
    exit 1
fi
declarations_cases=0
for source in tests/declarations/*.pcy; do
    name=${source##*/}
    name=${name%.pcy}
    case "$name" in
    *.import) continue ;;
    esac
    work_dir="$work/declarations-$name"
    mkdir -p "$work_dir"
    cp "$source" "$work_dir/input.txt"
    if [ -f "tests/declarations/$name.import.pcy" ]; then
        cp "tests/declarations/$name.import.pcy" "$work_dir/input2.txt"
    else
        : >"$work_dir/input2.txt"
    fi
    if ! (cd "$work_dir" && "$declarations_probe" >stdout.txt 2>stderr.txt); then
        echo "FAIL declarations/$name: the declaration driver failed" >&2
        exit 1
    fi
    if [ -s "$work_dir/stderr.txt" ]; then
        echo "FAIL declarations/$name: unexpected stderr" >&2
        exit 1
    fi
    if ! cmp -s "$work_dir/stdout.txt" "tests/declarations/$name.expected"; then
        echo "FAIL declarations/$name: section differs" >&2
        exit 1
    fi
    declarations_cases=$((declarations_cases + 1))
done
if [ "$declarations_cases" -eq 0 ]; then
    echo "verify: no declarations corpus cases found" >&2
    exit 1
fi
echo "ok declarations corpus ($declarations_cases cases)"

expressions_probe="$work/expressions-probe"
if ! "$purr" build selfhost/expressions.pcy -o "$expressions_probe" >/dev/null; then
    echo "FAIL expressions corpus: building selfhost/expressions.pcy failed" >&2
    exit 1
fi
expression_cases=0
for source in tests/expressions/*.pcy; do
    name=${source##*/}
    name=${name%.pcy}
    case "$name" in
    *.import) continue ;;
    esac
    work_dir="$work/expressions-$name"
    mkdir -p "$work_dir"
    cp "$source" "$work_dir/input.txt"
    if [ -f "tests/expressions/$name.import.pcy" ]; then
        cp "tests/expressions/$name.import.pcy" "$work_dir/input2.txt"
    else
        : >"$work_dir/input2.txt"
    fi
    if ! (cd "$work_dir" && "$expressions_probe" >stdout.txt 2>stderr.txt); then
        echo "FAIL expressions/$name: the expression driver failed" >&2
        exit 1
    fi
    if [ -s "$work_dir/stderr.txt" ]; then
        echo "FAIL expressions/$name: unexpected stderr" >&2
        exit 1
    fi
    if ! cmp -s "$work_dir/stdout.txt" "tests/expressions/$name.expected"; then
        echo "FAIL expressions/$name: renderings differ" >&2
        exit 1
    fi
    expression_cases=$((expression_cases + 1))
done
if [ "$expression_cases" -eq 0 ]; then
    echo "verify: no expression corpus cases found" >&2
    exit 1
fi
echo "ok expressions corpus ($expression_cases cases)"

functions_probe="$work/functions-probe"
if ! "$purr" build selfhost/functions.pcy -o "$functions_probe" >/dev/null; then
    echo "FAIL functions corpus: building selfhost/functions.pcy failed" >&2
    exit 1
fi
function_cases=0
for source in tests/functions/*.pcy; do
    name=${source##*/}
    name=${name%.pcy}
    case "$name" in
    *.import) continue ;;
    esac
    work_dir="$work/functions-$name"
    mkdir -p "$work_dir"
    cp "$source" "$work_dir/input.txt"
    if [ -f "tests/functions/$name.import.pcy" ]; then
        cp "tests/functions/$name.import.pcy" "$work_dir/input2.txt"
    else
        : >"$work_dir/input2.txt"
    fi
    if ! (cd "$work_dir" && "$functions_probe" >stdout.txt 2>stderr.txt); then
        echo "FAIL functions/$name: the function driver failed" >&2
        exit 1
    fi
    if [ -s "$work_dir/stderr.txt" ]; then
        echo "FAIL functions/$name: unexpected stderr" >&2
        exit 1
    fi
    if ! cmp -s "$work_dir/stdout.txt" "tests/functions/$name.expected"; then
        echo "FAIL functions/$name: bodies differ" >&2
        exit 1
    fi
    function_cases=$((function_cases + 1))
done
if [ "$function_cases" -eq 0 ]; then
    echo "verify: no function corpus cases found" >&2
    exit 1
fi
echo "ok functions corpus ($function_cases cases)"

loader_probe="$work/loader-probe"
if ! "$purr" build selfhost/load.pcy -o "$loader_probe" >/dev/null; then
    echo "FAIL loader corpus: building selfhost/load.pcy failed" >&2
    exit 1
fi
loader_trees=0
for case_dir in tests/loader/*/; do
    name=${case_dir%/}
    name=${name##*/}
    work_dir="$work/loader-$name"
    mkdir -p "$work_dir"
    printf '%s' "$root/tests/loader/$name/main.pcy" >"$work_dir/input.txt"
    if ! (cd "$work_dir" && "$loader_probe" >stdout.txt 2>stderr.txt); then
        echo "FAIL loader/$name: the loader driver failed" >&2
        exit 1
    fi
    if [ -s "$work_dir/stderr.txt" ]; then
        echo "FAIL loader/$name: unexpected stderr" >&2
        exit 1
    fi
    sed "s|%LOADER%|$root/tests/loader|g" "tests/loader/$name.expected" >"$work_dir/expected.txt"
    if ! cmp -s "$work_dir/stdout.txt" "$work_dir/expected.txt"; then
        echo "FAIL loader/$name: output differs" >&2
        exit 1
    fi
    loader_trees=$((loader_trees + 1))
done
if [ "$loader_trees" -eq 0 ]; then
    echo "verify: no loader corpus trees found" >&2
    exit 1
fi
echo "ok loader corpus ($loader_trees trees)"

loader_env_cases=0
for source in tests/loader-env/*/; do
    name=${source%/}
    name=${name##*/}
    copy_path="$work/loader-env-$name"
    cp -R "tests/loader-env/$name" "$copy_path"
    work_dir="$work/loader-env-work-$name"
    mkdir -p "$work_dir"
    printf '%s' "$copy_path/main.pcy" >"$work_dir/input.txt"
    (
        while IFS='=' read -r key value || [ -n "$key" ]; do
            [ -z "$key" ] && continue
            case "$key" in
            \#*) continue ;;
            esac
            value=$(printf '%s' "$value" | sed "s|%ROOT%|$copy_path|g")
            export "$key=$value"
        done <"tests/loader-env/$name/env"
        cd "$work_dir"
        "$loader_probe" >stdout.txt 2>stderr.txt
    )
    if [ -s "$work_dir/stderr.txt" ]; then
        echo "FAIL loader-env/$name: unexpected stderr" >&2
        exit 1
    fi
    sed "s|%ROOT%|$copy_path|g" "tests/loader-env/$name.expected" >"$work_dir/expected.txt"
    if ! cmp -s "$work_dir/stdout.txt" "$work_dir/expected.txt"; then
        echo "FAIL loader-env/$name: output differs" >&2
        exit 1
    fi
    loader_env_cases=$((loader_env_cases + 1))
done
if [ "$loader_env_cases" -eq 0 ]; then
    echo "verify: no loader environment cases found" >&2
    exit 1
fi
echo "ok loader environment ($loader_env_cases cases)"

unit_probe="$work/unit-probe"
if ! "$purr" build selfhost/loadunit.pcy -o "$unit_probe" >/dev/null; then
    echo "FAIL codegen corpus: building selfhost/loadunit.pcy failed" >&2
    exit 1
fi
unit_cases=0
for source in tests/codegen/*.pcy; do
    name=${source##*/}
    name=${name%.pcy}
    work_dir="$work/codegen-$name"
    mkdir -p "$work_dir"
    printf '%s' "$root/$source" >"$work_dir/input.txt"
    if ! (cd "$work_dir" && "$unit_probe" >stdout.txt 2>stderr.txt); then
        echo "FAIL codegen/$name: the unit driver failed" >&2
        exit 1
    fi
    if [ -s "$work_dir/stderr.txt" ]; then
        echo "FAIL codegen/$name: unexpected stderr" >&2
        exit 1
    fi
    if ! cmp -s "$work_dir/stdout.txt" "tests/codegen/$name.expected"; then
        echo "FAIL codegen/$name: unit differs" >&2
        exit 1
    fi
    unit_cases=$((unit_cases + 1))
done
if [ "$unit_cases" -eq 0 ]; then
    echo "verify: no codegen corpus cases found" >&2
    exit 1
fi
echo "ok codegen corpus ($unit_cases units)"

bad_probe="$work/bad-probe"
if ! "$purr" build selfhost/native.pcy -o "$bad_probe" >/dev/null; then
    echo "FAIL native bad corpus: building selfhost/native.pcy failed" >&2
    exit 1
fi
bad_cases=0
for source in tests/native/bad/*.pcy; do
    name=${source##*/}
    name=${name%.pcy}
    work_dir="$work/bad-$name"
    mkdir -p "$work_dir"
    sed "s|%BAD%|$root/tests/native/bad|g" "tests/native/bad/$name.expected" >"$work_dir/expected.txt"
    if (cd "$work_dir" && "$bad_probe" lower "$root/$source" >stdout.txt 2>stderr.txt); then
        echo "FAIL native/$name: lowering unexpectedly succeeded" >&2
        exit 1
    else
        status=$?
    fi
    if [ "$status" -ne 1 ]; then
        echo "FAIL native/$name: status $status, want 1" >&2
        exit 1
    fi
    if [ -s "$work_dir/stderr.txt" ]; then
        echo "FAIL native/$name: unexpected stderr" >&2
        exit 1
    fi
    if ! cmp -s "$work_dir/stdout.txt" "$work_dir/expected.txt"; then
        echo "FAIL native/$name: diagnostic differs" >&2
        exit 1
    fi
    bad_cases=$((bad_cases + 1))
done
if [ "$bad_cases" -eq 0 ]; then
    echo "verify: no native bad corpus cases found" >&2
    exit 1
fi
echo "ok native bad corpus ($bad_cases diagnostics)"

directive_probe="$work/directive-probe"
if ! "$purr" build selfhost/codegen.pcy -o "$directive_probe" >/dev/null; then
    echo "FAIL codegen directives: building selfhost/codegen.pcy failed" >&2
    exit 1
fi
directive_cases=0
for source in tests/codegen-directives/*.txt; do
    name=${source##*/}
    name=${name%.txt}
    work_dir="$work/directive-$name"
    mkdir -p "$work_dir"
    cp "$source" "$work_dir/input.txt"
    if ! (cd "$work_dir" && "$directive_probe" >stdout.txt 2>stderr.txt); then
        echo "FAIL directive/$name: the codegen driver failed" >&2
        exit 1
    fi
    if [ -s "$work_dir/stderr.txt" ]; then
        echo "FAIL directive/$name: unexpected stderr" >&2
        exit 1
    fi
    if ! cmp -s "$work_dir/stdout.txt" "tests/codegen-directives/$name.expected"; then
        echo "FAIL directive/$name: output differs" >&2
        exit 1
    fi
    directive_cases=$((directive_cases + 1))
done
if [ "$directive_cases" -eq 0 ]; then
    echo "verify: no codegen directive cases found" >&2
    exit 1
fi
echo "ok codegen directives ($directive_cases files)"

unit_error_probe="$work/unit-error-probe"
if ! "$purr" build selfhost/unit.pcy -o "$unit_error_probe" >/dev/null; then
    echo "FAIL unit error corpus: building selfhost/unit.pcy failed" >&2
    exit 1
fi
unit_error_cases=0
for source in tests/unit-errors/*.pcy; do
    name=${source##*/}
    name=${name%.pcy}
    case "$name" in
    *.import) continue ;;
    esac
    work_dir="$work/unit-error-$name"
    mkdir -p "$work_dir"
    cp "$source" "$work_dir/input.txt"
    if [ -f "tests/unit-errors/$name.import.pcy" ]; then
        cp "tests/unit-errors/$name.import.pcy" "$work_dir/input2.txt"
    else
        : >"$work_dir/input2.txt"
    fi
    if ! (cd "$work_dir" && "$unit_error_probe" >stdout.txt 2>stderr.txt); then
        echo "FAIL unit-error/$name: the unit driver failed" >&2
        exit 1
    fi
    if [ -s "$work_dir/stderr.txt" ]; then
        echo "FAIL unit-error/$name: unexpected stderr" >&2
        exit 1
    fi
    if ! cmp -s "$work_dir/stdout.txt" "tests/unit-errors/$name.expected"; then
        echo "FAIL unit-error/$name: rejection differs" >&2
        exit 1
    fi
    unit_error_cases=$((unit_error_cases + 1))
done
if [ "$unit_error_cases" -eq 0 ]; then
    echo "verify: no unit-error cases found" >&2
    exit 1
fi
echo "ok unit error corpus ($unit_error_cases cases)"

corpus=0
for source in tests/native/*.pcy; do
    name=${source##*/}
    name=${name%.pcy}
    case_dir="$work/native-$name"
    mkdir -p "$case_dir"
    if ! "$purr" build "$source" -o "$case_dir/program" >/dev/null; then
        echo "FAIL native/$name: build failed" >&2
        exit 1
    fi
    set --
    if [ -f "tests/native/$name.args" ]; then
        while IFS= read -r argument || [ -n "$argument" ]; do
            set -- "$@" "$argument"
        done <"tests/native/$name.args"
    fi
    if (cd "$case_dir" && ./program "$@" >stdout.txt 2>stderr.txt); then
        status=0
    else
        status=$?
    fi
    if ! cmp -s "$case_dir/stdout.txt" "tests/native/$name.expected"; then
        echo "FAIL native/$name: output differs" >&2
        exit 1
    fi
    expected_status=0
    if [ -f "tests/native/$name.status" ]; then
        expected_status=$(cat "tests/native/$name.status")
    fi
    if [ "$status" -ne "$expected_status" ]; then
        echo "FAIL native/$name: status $status, want $expected_status" >&2
        exit 1
    fi
    if [ -f "tests/native/$name.stderr" ]; then
        if ! cmp -s "$case_dir/stderr.txt" "tests/native/$name.stderr"; then
            echo "FAIL native/$name: stderr differs" >&2
            exit 1
        fi
    elif [ -s "$case_dir/stderr.txt" ]; then
        echo "FAIL native/$name: unexpected stderr" >&2
        exit 1
    fi
    echo "ok native/$name"
    corpus=$((corpus + 1))
done
if [ "$corpus" -eq 0 ]; then
    echo "verify: no native corpus programs found" >&2
    exit 1
fi

cli="$work/cli"
mkdir -p "$cli"
if ! "$purr" --help >"$cli/help.txt"; then
    echo "FAIL cli/help: status" >&2
    exit 1
fi
if ! cmp -s "$cli/help.txt" tests/cli/help.expected; then
    echo "FAIL cli/help: output differs" >&2
    exit 1
fi
echo "ok cli/help"

if ! (cd "$cli" && "$purr" new demo >new.out 2>new.err); then
    echo "FAIL cli/new: status" >&2
    exit 1
fi
if [ ! -f "$cli/demo/src/main.pcy" ]; then
    echo "FAIL cli/new: src/main.pcy is missing" >&2
    exit 1
fi
if ! (cd "$cli/demo" && "$purr" run >run.out 2>run.err); then
    echo "FAIL cli/new: the generated project does not run" >&2
    exit 1
fi
if ! cmp -s "$cli/demo/run.out" tests/cli/new_run.expected; then
    echo "FAIL cli/new: project output differs" >&2
    exit 1
fi
echo "ok cli/new"

mkdir -p "$cli/demo/tests"
cp tests/cli/project_test.pcy "$cli/demo/tests/project_test.pcy"
if ! (cd "$cli/demo" && "$purr" test >test.out 2>test.err); then
    echo "FAIL cli/test: status" >&2
    exit 1
fi
if ! cmp -s "$cli/demo/test.out" tests/cli/test.expected; then
    echo "FAIL cli/test: output differs" >&2
    exit 1
fi
echo "ok cli/test"

if ! "$purr" doc tests/cli/documented.pcy >"$cli/doc.out"; then
    echo "FAIL cli/doc: status" >&2
    exit 1
fi
if ! cmp -s "$cli/doc.out" tests/cli/documented.md; then
    echo "FAIL cli/doc: output differs" >&2
    exit 1
fi
echo "ok cli/doc"

cp tests/cli/unformatted.pcy "$cli/format.pcy"
if (cd "$cli" && "$purr" fmt --check format.pcy >fmt.out 2>fmt.err); then
    echo "FAIL cli/fmt: --check accepted an unformatted file" >&2
    exit 1
else
    fmt_status=$?
fi
if [ "$fmt_status" -ne 1 ]; then
    echo "FAIL cli/fmt: --check exited $fmt_status, want 1" >&2
    exit 1
fi
if ! cmp -s "$cli/fmt.out" tests/cli/fmt_check.expected; then
    echo "FAIL cli/fmt: --check output differs" >&2
    exit 1
fi
if ! (cd "$cli" && "$purr" fmt format.pcy >fmt-run.out 2>fmt-run.err); then
    echo "FAIL cli/fmt: formatting failed" >&2
    exit 1
fi
if ! cmp -s "$cli/format.pcy" tests/cli/formatted.pcy; then
    echo "FAIL cli/fmt: formatted output differs" >&2
    exit 1
fi
if ! (cd "$cli" && "$purr" fmt --check format.pcy >fmt-ok.out 2>fmt-ok.err); then
    echo "FAIL cli/fmt: formatted file is not accepted" >&2
    exit 1
fi
echo "ok cli/fmt"

stage_b="$work/purr-stage-b"
stage_c="$work/purr-stage-c"
if ! "$purr" build "purr.pcy" -o "$stage_b" >/dev/null; then
    echo "FAIL fixpoint: stage B build failed" >&2
    exit 1
fi
if ! "$stage_b" build "purr.pcy" -o "$stage_c" >/dev/null; then
    echo "FAIL fixpoint: stage C build failed" >&2
    exit 1
fi
if ! cmp -s "$stage_b" "$stage_c"; then
    echo "FAIL fixpoint: stage B and stage C differ" >&2
    exit 1
fi
echo "ok fixpoint"

printf 'verified %d fixtures, %d checker cases, %d parser cases, %d semantics cases, %d declaration cases, %d expression cases, %d function cases, %d loader trees, %d loader environment cases, %d codegen units, %d directive files, %d unit-error cases, %d native bad diagnostics, %d native corpus programs, and the CLI checks\n' "$verified" "$checker_cases" "$parser_cases" "$semantics_cases" "$declarations_cases" "$expression_cases" "$function_cases" "$loader_trees" "$loader_env_cases" "$unit_cases" "$directive_cases" "$unit_error_cases" "$bad_cases" "$corpus"
