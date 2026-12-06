#!/usr/bin/env bash
# WorldOL: 提交本地引擎改动 -> 推送触发 GitHub Actions (macOS) 构建 IPA -> 下载产物并注入完整资源。
# 在能访问 GitHub 且已登录（git credential 可用）的终端执行：
#   bash build-and-ship.sh
set -euo pipefail
cd "$(dirname "$0")"

echo ">>> 1/4 本地校验（编译 + 测试）"
export GOPATH="$PWD/tools/gopath"
export GOMODCACHE="$GOPATH/pkg/mod"
export GOPROXY="https://goproxy.cn,direct"
export GOSUMDB=off
GO="$PWD/tools/go-install/go/bin/go"
[ -x "$GO" ] || { echo "缺少便携版 Go：tools/go-install/go/bin/go"; exit 1; }
CGO_ENABLED=1 "$GO" build ./cmd/... ./pkg/... ./mobile/...
CGO_ENABLED=1 "$GO" test ./pkg/...

echo ">>> 2/4 提交并推送（push 到 main 自动触发 build-ios-ipa.yml）"
git add -A
if [ -n "$(git status --porcelain)" ]; then
  git commit -m "feat: playable engine + full assets + live GM/web view"
fi
git push origin main

echo ">>> 3/4 等待 GitHub Actions 完成"
RUN_ID=$(curl -fsSL "https://api.github.com/repos/Chen-X110/World/actions/workflows/build-ios-ipa.yml/runs?per_page=1" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); print(d["workflow_runs"][0]["id"])')
echo "run_id=$RUN_ID"
for i in $(seq 1 60); do
  STATUS=$(curl -fsSL "https://api.github.com/repos/Chen-X110/World/actions/runs/$RUN_ID" \
    | python3 -c 'import sys,json; d=json.load(sys.stdin); print(d["status"], d.get("conclusion") or "")')
  echo "  [$i] $STATUS"
  case "$STATUS" in
    completed*) break ;;
  esac
  sleep 20
done

echo ">>> 4/4 下载 IPA + 注入完整资源"
ART=$(curl -fsSL "https://api.github.com/repos/Chen-X110/World/actions/runs/$RUN_ID/artifacts" \
  | python3 -c 'import sys,json; d=json.load(sys.stdin); print(next(a["id"] for a in d["artifacts"] if "IPA" in a["name"]))')
mkdir -p dist/ship
# GitHub 私有产物需登录；public 仓库可用 nightly.link 匿名镜像
curl -fsSL --retry 3 \
  "https://nightly.link/Chen-X110/World/actions/runs/$RUN_ID/WorldOL-Native-iOS-IPA.zip" \
  -o dist/ship/artifact.zip
unzip -q -o dist/ship/artifact.zip -d dist/ship/extract
rm -rf dist/ship/final && mkdir -p dist/ship/final
unzip -q -o dist/ship/extract/WorldOL-Native-iOS.ipa -d dist/ship/final
cp -R assets_pack/. dist/ship/final/Payload/WorldOL.app/assets_pack/
cp -R mods/. dist/ship/final/Payload/WorldOL.app/mods/
python3 tools/pack_ipa.py dist/ship/final/Payload/WorldOL.app dist/WorldOL-iOS-full.ipa
echo ">>> 完成：dist/WorldOL-iOS-full.ipa"
ls -lh dist/WorldOL-iOS-full.ipa
