#!/usr/bin/env bash
# base.sh — drive MuMu (adb) to capture base.apk screens for 1:1 comparison.
#   ./tools/base.sh shot <out.png>
#   ./tools/base.sh tap <x> <y>            (in 1440x2560 device pixels)
#   ./tools/base.sh seq "tap 1365 2490; sleep 1; shot out.png"
set -u
ADB=/d/Toll/MuMuPlayer/nx_main/adb.exe
DEV=${DEV:-emulator-5554}
cmd=${1:-}
shift || true
case "$cmd" in
  shot)
    out=$1
    "$ADB" -s "$DEV" exec-out screencap -p > "$out"
    echo "shot -> $out ($(stat -c%s "$out" 2>/dev/null || echo '?') bytes)"
    ;;
  tap)
    "$ADB" -s "$DEV" shell input tap "$1" "$2"
    echo "tap $1 $2"
    ;;
  swipe)
    "$ADB" -s "$DEV" shell input swipe "$1" "$2" "$3" "$4" "${5:-300}"
    echo "swipe $1 $2 $3 $4"
    ;;
  key)
    "$ADB" -s "$DEV" shell input keyevent "$1"
    echo "key $1"
    ;;
  fg)
    "$ADB" -s "$DEV" shell dumpsys window | grep -E 'mCurrentFocus' | head -2
    ;;
  *)
    echo "usage: base.sh shot|tap|swipe|key|fg ..."
    ;;
esac
