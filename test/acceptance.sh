#!/usr/bin/env bash
set -euo pipefail

BINARY="./todo"
DB=$(mktemp /tmp/todo-mgmt-test-XXXXXX.db)
export TODO_DB="$DB"
trap "rm -f $DB" EXIT

PASS=0
FAIL=0

check() {
  local name="$1"; shift
  if "$@" >/dev/null 2>&1; then
    echo "  ✅ $name"
    PASS=$((PASS + 1))
  else
    echo "  ❌ $name"
    FAIL=$((FAIL + 1))
  fi
}

check_output() {
  local name="$1"
  local expected="$2"
  shift 2
  local out
  out=$("$@" 2>&1) || true
  if echo "$out" | grep -qF "$expected"; then
    echo "  ✅ $name"
    PASS=$((PASS + 1))
  else
    echo "  ❌ $name (expected '$expected')"
    echo "     got: $(echo "$out" | head -3)"
    FAIL=$((FAIL + 1))
  fi
}

echo "=== todo-mgmt acceptance tests ==="
echo ""

# --- add ---
echo "add:"
check_output "add task" "first task" $BINARY add "first task"
check_output "add second" "second task" $BINARY add "second task"
check_output "add third" "third task" $BINARY add "third task"

echo ""

# --- next ---
echo "next:"
check_output "next returns first" "first task" $BINARY next

echo ""

# --- list ---
echo "list:"
OUT=$($BINARY list 2>&1)
if echo "$OUT" | grep -qF "first task" && echo "$OUT" | grep -qF "second task"; then
  echo "  ✅ list shows pending tasks"
  PASS=$((PASS + 1))
else
  echo "  ❌ list shows pending tasks"
  FAIL=$((FAIL + 1))
fi

echo ""

# --- done (with prefix match) ---
echo "done:"
FIRST_ID=$($BINARY next 2>&1 | grep '"id"' | head -1 | sed 's/.*: "//;s/".*//')
PREFIX=${FIRST_ID:0:10}
check_output "done with prefix" "done" $BINARY done "$PREFIX"
check_output "next advances" "second task" $BINARY next

echo ""

# --- skip ---
echo "skip:"
SECOND_ID=$($BINARY next 2>&1 | grep '"id"' | head -1 | sed 's/.*: "//;s/".*//')
PREFIX2=${SECOND_ID:0:10}
check_output "skip task" "skipped" $BINARY skip "$PREFIX2"
check_output "next after skip" "third task" $BINARY next

echo ""

# --- note ---
echo "note:"
THIRD_ID=$($BINARY next 2>&1 | grep '"id"' | head -1 | sed 's/.*: "//;s/".*//')
PREFIX3=${THIRD_ID:0:10}
check_output "add note" "tried approach X" $BINARY note "$PREFIX3" "tried approach X"
check_output "note appends" "second note" $BINARY note "$PREFIX3" "second note"

echo ""

# --- list --all ---
echo "list --all:"
OUT=$($BINARY list --all 2>&1)
if echo "$OUT" | grep -qF "done" && echo "$OUT" | grep -qF "skipped" && echo "$OUT" | grep -qF "todo"; then
  echo "  ✅ list --all shows all statuses"
  PASS=$((PASS + 1))
else
  echo "  ❌ list --all shows all statuses"
  FAIL=$((FAIL + 1))
fi

echo ""

# --- clear ---
echo "clear:"
$BINARY done "$PREFIX3" >/dev/null 2>&1
check_output "clear removes done/skipped" "Cleared" $BINARY clear
OUT=$($BINARY list --all 2>&1)
if echo "$OUT" | grep -qF '[]'; then
  echo "  ✅ all tasks cleared"
  PASS=$((PASS + 1))
else
  echo "  ❌ all tasks cleared"
  FAIL=$((FAIL + 1))
fi

echo ""

# --- empty next ---
echo "edge cases:"
check_output "next on empty list" "null" $BINARY next

echo ""
echo "=== Results: $PASS passed, $FAIL failed ==="
[ "$FAIL" -eq 0 ] && exit 0 || exit 1
