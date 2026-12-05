#!/usr/bin/env bash
# WorldOL -> IPA 一键构建（必须在 macOS 上执行，Windows 无法产出 IPA）
# 用法：
#   bash ios/build-ipa.sh                       # ad-hoc 签名，装到已注册设备
#   TEAM_ID=XXXXXXXXXX bash ios/build-ipa.sh    # 开发者签名，可分发
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

TEAM_ID="${TEAM_ID:-}"
BUNDLE_ID="${BUNDLE_ID:-com.personal.worldol.native}"
SCHEME="WorldOL"
OUT="$ROOT/build/ipa"

log() { printf '\n>>> %s\n' "$*"; }

log "1/5 工具链检查"
for c in go xcodebuild xcodegen; do
  command -v "$c" >/dev/null 2>&1 || { echo "缺少 $c，先装：brew install go xcodegen + Xcode 16+"; exit 1; }
done
GOVER="$(go env GOVERSION)"
case "$GOVER" in
  go1.2[5-9]*|go1.[3-9]*) ;;
  *) echo "需要 Go 1.25+，当前 $GOVER"; exit 1 ;;
esac
xcodebuild -version

log "2/5 gomobile 初始化（Ebitengine 维护的 fork，与 go.mod 一致）"
go install github.com/ebitengine/gomobile/cmd/gomobile@latest
export PATH="$(go env GOPATH)/bin:$PATH"
gomobile init

log "3/5 编译 Go 引擎 -> ios/Mobile.xcframework"
gomobile bind -target=ios -o ios/Mobile.xcframework ./mobile

log "4/5 生成 Xcode 工程"
xcodegen generate --spec ios/project.yml --project ios/WorldOL.xcodeproj

log "5/5 archive + 导出 IPA"
mkdir -p "$OUT" "$ROOT/build"
if [ -n "$TEAM_ID" ]; then
  SIGN_ARGS=(CODE_SIGNING_ALLOWED=YES CODE_SIGNING_REQUIRED=YES DEVELOPMENT_TEAM="$TEAM_ID" CODE_SIGN_IDENTITY="iPhone Developer")
  METHOD="development"
  STYLE="automatic"
  TEAM_KEY="<key>teamID</key><string>${TEAM_ID}</string>"
else
  SIGN_ARGS=(CODE_SIGNING_ALLOWED=YES CODE_SIGNING_REQUIRED=YES CODE_SIGN_IDENTITY="-")
  METHOD="ad-hoc"
  STYLE="manual"
  TEAM_KEY=""
fi

xcodebuild -project ios/WorldOL.xcodeproj -scheme "$SCHEME" \
  -configuration Release \
  -destination 'generic/platform=iOS' \
  -archivePath "$ROOT/build/WorldOL.xcarchive" \
  "${SIGN_ARGS[@]}" \
  PRODUCT_BUNDLE_IDENTIFIER="$BUNDLE_ID" \
  archive

cat > ios/ExportOptions.plist <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>method</key><string>${METHOD}</string>
  ${TEAM_KEY}
  <key>signingStyle</key><string>${STYLE}</string>
  <key>stripSwiftSymbols</key><true/>
  <key>compileBitcode</key><false/>
</dict>
</plist>
EOF

xcodebuild -exportArchive \
  -archivePath "$ROOT/build/WorldOL.xcarchive" \
  -exportPath "$OUT" \
  -exportOptionsPlist ios/ExportOptions.plist

log "完成：${OUT}/WorldOL.ipa"
ls -lh "$OUT"
