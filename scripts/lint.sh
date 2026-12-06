#!/usr/bin/env python3
"""Repository architecture and UI-hygiene checks.

Enforces invariants previously documented only in prose:
1. Local NSEvent monitors live solely in KeyDownMonitor.swift.
2. Process execution goes solely through CommandExecutor -> ProcessRunner.
3. Views do not read raw hiddenGroups / hideUngrouped (use CommandsManager.groupVisibility).
4. Bridged AppKit text inputs guard text write-backs with hasMarkedText() / syncTextPreservingMarkedText.
5. Plain buttons include contentShape(Rectangle()) so padding stays clickable.
6. PaletteCoordinator's $settings subscription does not re-read settingsManager.settings.
7. InterfaceStyle color hex values match site/tokens.css (light and dark).
"""

from __future__ import annotations

import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parent.parent
SOURCES = ROOT / "Sources"


def swift_files(base: pathlib.Path = SOURCES) -> list[pathlib.Path]:
    return sorted(base.rglob("*.swift"))


def rel(path: pathlib.Path) -> str:
    return path.relative_to(ROOT).as_posix()


def strip_line_comment(line: str) -> str:
    idx = line.find("//")
    return line[:idx] if idx >= 0 else line


def check_local_monitors(errors: list[str]) -> None:
    allowed = {"Sources/App/KeyDownMonitor.swift"}
    for path in swift_files():
        r = rel(path)
        if r in allowed:
            continue
        for lineno, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
            if "addLocalMonitorForEvents" in strip_line_comment(line):
                errors.append(
                    f"[key-monitor] {r}:{lineno}: use KeyDownMonitor instead of raw NSEvent.addLocalMonitorForEvents"
                )


def check_process_seam(errors: list[str]) -> None:
    allowed_runner = {"Sources/App/CommandExecutor.swift", "Sources/App/ProcessRunner.swift"}
    allowed_process = {"Sources/App/ProcessRunner.swift"}
    for path in swift_files():
        r = rel(path)
        for lineno, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
            code = strip_line_comment(line)
            if r not in allowed_runner and re.search(r"\bProcessRunner\b", code):
                errors.append(
                    f"[exec-seam] {r}:{lineno}: execute commands via CommandExecutor, not ProcessRunner directly"
                )
            if r not in allowed_process and re.search(r"\bProcess\s*\(", code):
                errors.append(
                    f"[exec-seam] {r}:{lineno}: instantiate Process() only inside ProcessRunner.swift"
                )


def check_views_group_visibility(errors: list[str]) -> None:
    view_files = list(swift_files(SOURCES / "App" / "Views")) + [
        SOURCES / "App" / "CommandPaletteView.swift"
    ]
    for path in view_files:
        if not path.exists():
            continue
        r = rel(path)
        for lineno, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
            code = strip_line_comment(line)
            if re.search(r"\b(hiddenGroups|hideUngrouped)\b", code):
                errors.append(
                    f"[visibility-seam] {r}:{lineno}: read CommandsManager.groupVisibility instead of raw hiddenGroups/hideUngrouped"
                )


def check_bridged_inputs_marked_text(errors: list[str]) -> None:
    bridged_types = ("NSTextField", "NSSearchField", "NSTextView", "NSComboBox")
    struct_re = re.compile(r"\b(?:private\s+|internal\s+)?struct\s+(\w+)\s*:\s*NSViewRepresentable\b")
    for path in swift_files():
        text = path.read_text(encoding="utf-8")
        lines = text.splitlines()
        for match in struct_re.finditer(text):
            name = match.group(1)
            start_pos = match.start()
            # Slice until next top-level struct/class/enum/extension or EOF
            brace_idx = text.find("{", match.end())
            if brace_idx < 0:
                continue
            depth = 0
            end_pos = len(text)
            for i in range(brace_idx, len(text)):
                ch = text[i]
                if ch == "{":
                    depth += 1
                elif ch == "}":
                    depth -= 1
                    if depth == 0:
                        end_pos = i + 1
                        break
            block = text[start_pos:end_pos]
            if not any(t in block for t in bridged_types):
                continue
            update_match = re.search(r"func\s+updateNSView\b[^{]*\{", block)
            if not update_match:
                continue
            ub_start = update_match.end() - 1
            depth = 0
            ub_end = len(block)
            for i in range(ub_start, len(block)):
                ch = block[i]
                if ch == "{":
                    depth += 1
                elif ch == "}":
                    depth -= 1
                    if depth == 0:
                        ub_end = i + 1
                        break
            update_body = block[ub_start:ub_end]
            writes_text = (
                ".stringValue =" in update_body
                or ".string =" in update_body
                or "syncTextPreservingMarkedText" in update_body
            )
            if writes_text and (
                "hasMarkedText" not in update_body
                and "syncTextPreservingMarkedText" not in update_body
            ):
                lineno = text[:start_pos].count("\n") + 1
                errors.append(
                    f"[ime-guard] {rel(path)}:{lineno}: {name}.updateNSView writes text without hasMarkedText() / syncTextPreservingMarkedText protection"
                )


def check_plain_button_hit_shape(errors: list[str]) -> None:
    for path in swift_files():
        r = rel(path)
        lines = path.read_text(encoding="utf-8").splitlines()
        for idx, line in enumerate(lines):
            if ".buttonStyle(.plain)" not in strip_line_comment(line):
                continue
            window_start = max(0, idx - 12)
            window_end = min(len(lines), idx + 6)
            snippet = "\n".join(lines[window_start:window_end])
            # Also allow helper label methods in the same file (e.g. groupRowLabel) that apply contentShape(Rectangle()).
            if ".contentShape(Rectangle())" in snippet:
                continue
            helper_call = re.search(r"\b(\w+Label)\s*\(", "\n".join(lines[max(0, idx - 4) : idx + 1]))
            if helper_call:
                fn_name = helper_call.group(1)
                fn_match = re.search(rf"func\s+{re.escape(fn_name)}\b[\s\S]{{0,1200}}\.contentShape\(Rectangle\(\)\)", "\n".join(lines))
                if fn_match:
                    continue
            errors.append(
                f"[hit-area] {r}:{idx + 1}: .buttonStyle(.plain) must include .contentShape(Rectangle()) for full clickable padding"
            )


def check_palette_coordinator_settings_sink(errors: list[str]) -> None:
    path = SOURCES / "App" / "PaletteCoordinator.swift"
    text = path.read_text(encoding="utf-8")
    m = re.search(r"settingsManager\.\$settings[\s\S]*?\.store\(in:", text)
    if not m:
        errors.append("[snapshot] Sources/App/PaletteCoordinator.swift: missing settingsManager.$settings subscription")
        return
    if "settingsManager.settings" in m.group(0):
        lineno = text[: m.start()].count("\n") + 1
        errors.append(
            f"[snapshot] Sources/App/PaletteCoordinator.swift:{lineno}: do not re-read settingsManager.settings inside $settings sink"
        )


def check_design_token_parity(errors: list[str]) -> None:
    css_path = ROOT / "site" / "tokens.css"
    swift_path = SOURCES / "App" / "Views" / "InterfaceStyle.swift"
    if not css_path.exists() or not swift_path.exists():
        return
    css = css_path.read_text(encoding="utf-8")
    swift = swift_path.read_text(encoding="utf-8")

    light_block_m = re.search(r':root,\s*\[data-theme="light"\]\s*\{([\s\S]*?)\n\}', css)
    dark_block_m = re.search(r'\[data-theme="dark"\]\s*\{([\s\S]*?)\n\}', css)
    if not light_block_m or not dark_block_m:
        errors.append("[tokens] site/tokens.css: missing light/dark theme blocks")
        return

    def parse_vars(block: str) -> dict[str, str]:
        return {
            k: v.lower()
            for k, v in re.findall(r"--([\w-]+)\s*:\s*(#[0-9a-fA-F]{6})\b", block)
        }

    light_vars = parse_vars(light_block_m.group(1))
    dark_vars = parse_vars(dark_block_m.group(1))

    # Map InterfaceStyle Swift property -> site/tokens.css token name
    mapping = {
        "surface": "surface",
        "chrome": "chrome",
        "subtle": "subtle",
        "material": "material",
        "line": "line",
        "text": "text",
        "muted": "muted",
        "selectedText": "accent-text",
        "selectedRowText": "selected-text",
        "selection": "selection",
        "success": "success",
        "failure": "failure",
    }

    for swift_name, css_name in mapping.items():
        m = re.search(
            rf"static\s+let\s+{re.escape(swift_name)}\s*=\s*color\(light:\s*0x([0-9a-fA-F]{{6}}),\s*dark:\s*0x([0-9a-fA-F]{{6}})\)",
            swift,
        )
        if not m:
            errors.append(
                f"[tokens] Sources/App/Views/InterfaceStyle.swift: missing color token `{swift_name}`"
            )
            continue
        sw_light = f"#{m.group(1).lower()}"
        sw_dark = f"#{m.group(2).lower()}"
        if light_vars.get(css_name) != sw_light:
            errors.append(
                f"[tokens] light mismatch for `{swift_name}` (--{css_name}): InterfaceStyle={sw_light}, site/tokens.css={light_vars.get(css_name)}"
            )
        if dark_vars.get(css_name) != sw_dark:
            errors.append(
                f"[tokens] dark mismatch for `{swift_name}` (--{css_name}): InterfaceStyle={sw_dark}, site/tokens.css={dark_vars.get(css_name)}"
            )


def main() -> int:
    errors: list[str] = []
    check_local_monitors(errors)
    check_process_seam(errors)
    check_views_group_visibility(errors)
    check_bridged_inputs_marked_text(errors)
    check_plain_button_hit_shape(errors)
    check_palette_coordinator_settings_sink(errors)
    check_design_token_parity(errors)

    if errors:
        print("Lint failed:", file=sys.stderr)
        for err in errors:
            print(f"  - {err}", file=sys.stderr)
        return 1

    print("scripts/lint.sh: all 7 architecture and UI-hygiene checks passed.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
