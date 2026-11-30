#!/usr/bin/env python3
"""Ensure task rename strings exist in frontend locale files."""
import json
import sys
from pathlib import Path

TASKS = {
    "en": {
        "rename": "Rename",
        "rename_success": "Renamed successfully, you can retry now",
        "rename_tips": "Set a new destination filename, then retry the task",
        "rename_tips_suggested": "Suggested safe name (Chinese converted to pinyin). Edit if needed, then retry.",
    },
    "zh": {
        "rename": "改名",
        "rename_success": "改名成功，可点击重试",
        "rename_tips": "设置新的目标文件名后，再点击重试",
        "rename_tips_suggested": "已给出建议安全名（中文已转拼音），可修改后重试",
    },
    "zh-CN": {
        "rename": "改名",
        "rename_success": "改名成功，可点击重试",
        "rename_tips": "设置新的目标文件名后，再点击重试",
        "rename_tips_suggested": "已给出建议安全名（中文已转拼音），可修改后重试",
    },
    "zh-TW": {
        "rename": "改名",
        "rename_success": "改名成功，可點擊重試",
        "rename_tips": "設定新的目標檔名後，再點擊重試",
        "rename_tips_suggested": "已給出建議安全名（中文已轉拼音），可修改後重試",
    },
}


def patch_json(path: Path, keys: dict) -> None:
    if not path.exists():
        return
    data = json.loads(path.read_text(encoding="utf-8-sig"))
    changed = False
    for k, v in keys.items():
        if k not in data:
            data[k] = v
            changed = True
    if changed:
        path.write_text(
            json.dumps(data, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
        )
        print(f"patched {path}")
    else:
        print(f"skip {path} (already)")


def main(lang_root: str) -> None:
    root = Path(lang_root)
    for loc, keys in TASKS.items():
        patch_json(root / loc / "tasks.json", keys)


if __name__ == "__main__":
    main(sys.argv[1] if len(sys.argv) > 1 else "src/lang")
