#!/usr/bin/env bash
# Check that a repository follows the ai-workflow layout. Exit code 1 on errors.
# Usage: doctor.sh [TARGET_DIR]   (default: repository root containing this script, or .)
set -uo pipefail

if [ $# -ge 1 ]; then TARGET="$1"
elif git rev-parse --show-toplevel >/dev/null 2>&1; then TARGET="$(git rev-parse --show-toplevel)"
else TARGET="."; fi
cd "$TARGET" || exit 2

errors=0; warnings=0
ok()   { printf '  ✅ %s\n' "$*"; }
warn() { printf '  ⚠️  %s\n' "$*"; warnings=$((warnings+1)); }
err()  { printf '  ❌ %s\n' "$*"; errors=$((errors+1)); }

echo "==> ai-workflow 檢查：$(pwd)"

if [ -f AGENTS.md ]; then
  ok "AGENTS.md 存在"
  grep -q '<!-- ai-workflow:core:start -->' AGENTS.md && ok "AGENTS.md 含共用規則區塊" \
    || err "AGENTS.md 缺少 ai-workflow:core 區塊（重新執行 bootstrap.sh）"
  if grep -q '<!-- ai-workflow:project:start -->' AGENTS.md; then
    todos=$(awk '/ai-workflow:project:start/{p=1} /ai-workflow:project:end/{p=0} p' AGENTS.md | grep -c 'TODO' || true)
    [ "$todos" -eq 0 ] && ok "Project 區塊已填寫" || warn "AGENTS.md 的 Project 區塊還有 $todos 個 TODO"
  else
    warn "AGENTS.md 沒有 Project 區塊（請 AI 照 ai-workflow 的 template/AGENTS.md 補上並填寫）"
  fi
  lines=$(wc -l < AGENTS.md | tr -d ' ')
  [ "$lines" -le 200 ] || warn "AGENTS.md 有 $lines 行，建議精簡在 200 行內（每行都會佔用 context）"
else
  err "缺少 AGENTS.md"
fi

if [ -f CLAUDE.md ]; then
  grep -qE '^@AGENTS\.md[[:space:]]*$' CLAUDE.md && ok "CLAUDE.md 匯入 @AGENTS.md" \
    || err "CLAUDE.md 沒有匯入 @AGENTS.md"
else
  warn "缺少 CLAUDE.md（新版 Claude Code 會自動讀 AGENTS.md，但建議保留以相容舊版）"
fi

if [ -f .gemini/settings.json ] && grep -q '"AGENTS.md"' .gemini/settings.json; then
  ok ".gemini/settings.json 會載入 AGENTS.md"
else
  err ".gemini/settings.json 沒有設定 context.fileName 包含 AGENTS.md"
fi

if [ -d .agents/skills ]; then
  for dir in .agents/skills/*/; do
    [ -d "$dir" ] || continue
    name="$(basename "$dir")"; f="$dir/SKILL.md"
    if [ ! -f "$f" ]; then err "skill $name 缺少 SKILL.md"; continue; fi
    fm_name=$(awk 'NR==1&&$0!="---"{exit} NR>1&&$0=="---"{exit} /^name:/{sub(/^name:[ ]*/,"");print}' "$f")
    fm_desc=$(awk 'NR==1&&$0!="---"{exit} NR>1&&$0=="---"{exit} /^description:/{sub(/^description:[ ]*/,"");print}' "$f")
    [ "$fm_name" = "$name" ] || err "skill ${name}：frontmatter name（${fm_name}）必須與資料夾名稱相同"
    echo "$name" | grep -qE '^[a-z0-9]+(-[a-z0-9]+)*$' || err "skill ${name}：名稱只能用小寫英數與連字號"
    [ "${#name}" -le 64 ] || err "skill ${name}：名稱超過 64 字元"
    [ -n "$fm_desc" ] || err "skill ${name}：缺少 description"
    [ "${#fm_desc}" -le 1024 ] || err "skill ${name}：description 超過 1024 字元"
    link=".claude/skills/$name"
    if [ -L "$link" ]; then
      [ -f "$link/SKILL.md" ] && ok "skill ${name}（Claude 連結正常）" || err "skill ${name}：.claude/skills 連結失效"
    elif [ -d "$link" ]; then
      diff -rq "$dir" "$link" >/dev/null && ok "skill ${name}（Claude 複本同步）" \
        || err "skill ${name}：.claude/skills 複本與 .agents/skills 不一致（重新執行 bootstrap.sh --copy）"
    else
      err "skill ${name}：Claude Code 看不到（缺少 .claude/skills/${name}，重新執行 bootstrap.sh）"
    fi
  done
else
  err "缺少 .agents/skills/"
fi

[ -d docs/plans ] && ok "docs/plans/ 存在" || warn "缺少 docs/plans/"
[ -f docs/README.md ] && ok "docs/README.md 文件索引存在" || warn "缺少 docs/README.md 文件索引"

echo
if [ "$errors" -gt 0 ]; then echo "結果：$errors 個錯誤、$warnings 個警告"; exit 1; fi
echo "結果：通過（$warnings 個警告）"
