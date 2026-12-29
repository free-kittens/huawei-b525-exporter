# Builds the ANSI .nfo banner and the badges at the top of README.md, in the
# style of the free-kittens profile. GitHub shows it in colour inside an
# ```ansi code block.
# Run: python3 scripts/banner.py         (rewrites the banner in README.md)
#      python3 scripts/banner.py --check (fails if README.md is out of date)
import itertools
import os
import sys

# A slanted block font with a drop shadow, like the tag on the free-kittens
# profile. '#' is a block; each row is drawn one column further left than the
# one above, and the shadow falls one row down and to the right.
GLYPHS = {
    'B': ["#######..", "##....##.", "########.", "##.....##", "##.....##", "########."],
    '5': ["#########", "##.......", "########.", ".......##", "##.....##", ".#######."],
    '2': [".#######.", "##.....##", ".....###.", "...###...", ".###.....", "#########"],
}
WORD = "B525"
GAP = 3
W = 96

REPO = "free-kittens/huawei-b525-exporter"
IMAGE = "ghcr.io/" + REPO

METRICS = [
    ("huawei_b525_signal_value", "rsrp, rsrq, sinr, band, cell, tx power, mcs"),
    ("huawei_b525_traffic_value", "rates, bytes up and down, connect time"),
    ("huawei_b525_router_info", "cell, enodeb, band, plmn and mode as labels"),
    ("huawei_b525_exporter_scrape_error", "1 when the router couldn't be read"),
]

BADGES = [
    f"[![test](https://img.shields.io/github/actions/workflow/status/{REPO}/test.yml?branch=main&label=test&style=flat-square&color=b048b5)](https://github.com/{REPO}/actions/workflows/test.yml)",
    f"[![image](https://img.shields.io/github/actions/workflow/status/{REPO}/image.yml?label=image&style=flat-square&color=b048b5)](https://github.com/{REPO}/actions/workflows/image.yml)",
    f"[![commits](https://img.shields.io/github/actions/workflow/status/{REPO}/commits.yml?label=commits&style=flat-square&color=b048b5)](https://github.com/{REPO}/actions/workflows/commits.yml)",
    f"[![release](https://img.shields.io/github/v/release/{REPO}?display_name=tag&sort=semver&label=release&style=flat-square&color=b048b5)](https://github.com/{REPO}/releases)",
    f"[![go](https://img.shields.io/github/go-mod/go-version/{REPO}?style=flat-square&color=3b4cc0)](go.mod)",
    f"[![ghcr.io](https://img.shields.io/badge/ghcr.io-amd64%20%7C%20arm64-3b4cc0?style=flat-square)](https://github.com/{REPO}/pkgs/container/huawei-b525-exporter)",
    f"[![license](https://img.shields.io/github/license/{REPO}?style=flat-square&color=3b4cc0)](LICENSE)",
    "[![engineering baseline](https://img.shields.io/badge/engineering-baseline-3b4cc0?style=flat-square)](https://github.com/free-kittens/engineering-baseline)",
    "[![conventional commits](https://img.shields.io/badge/conventional%20commits-1.0.0-3b4cc0?style=flat-square)](https://www.conventionalcommits.org)",
]

ESC = "\x1b["


def c(code, s):
    return f"{ESC}{code}m{s}{ESC}0m"


def colour_runs(cells):
    """cells is a list of (char, colour or None); joins runs of one colour."""
    out = ""
    for col, grp in itertools.groupby(cells, key=lambda cell: cell[1]):
        txt = "".join(ch for ch, _ in grp)
        out += txt if col is None else c(col, txt)
    return out.rstrip()


def tag():
    """The word in the slanted font: blocks shade from white to purple, top
    to bottom, the shadow is blue, and a few drips run off the bottom."""
    shades = ["1;37", "1;37", "1;35", "1;35", "0;35", "0;35"]
    h = len(GLYPHS["B"])
    rows = ["".join(GLYPHS[ch][r] + "." * GAP for ch in WORD) for r in range(h)]
    width = len(rows[0]) + h + 2
    left = (W - width) // 2
    canvas = [[(" ", None)] * width for _ in range(h + 4)]

    def put(r, x, ch, col, over=False):
        if 0 <= r < len(canvas) and 0 <= x < width and (over or canvas[r][x][0] == " "):
            canvas[r][x] = (ch, col)

    for r, text in enumerate(rows):
        for x, p in enumerate(text):
            if p == "#":
                put(r, x + h - r, "█", shades[r], over=True)
    for r, text in enumerate(rows):
        for x, p in enumerate(text):
            if p == "#":
                put(r + 1, x + h - r + 1, "▒", "0;34")
                put(r + 1, x + h - r + 2, "▒", "0;34")
    for r, x, ch in [(h + 1, 3, "▌"), (h + 2, 3, "▘"), (h + 1, 18, "▌"), (h + 2, 18, "▌"),
                     (h + 3, 18, "▘"), (h + 1, 29, "▘"), (h + 1, 40, "▌"), (h + 2, 40, "▘")]:
        put(r, x, ch, "1;35")
    return [(" " * left + colour_runs(line)).rstrip() for line in canvas]


def center(s, visible):
    return " " * ((W - visible) // 2) + s


def section(name):
    return c("0;34", "══") + c("0;35", "[ ") + c("1;35", name) + c("0;35", " ]") + c("0;34", "═" * (W - 6 - len(name)))


def field(k, v, col="1;37"):
    return c("2;37", f"{k:<8}:") + " " + c(col, v)


def row(k1, v1, k2, v2, col2="1;37"):
    return "  " + field(k1, v1) + " " * (38 - 10 - len(v1)) + field(k2, v2, col2)


def banner():
    bar = "█" * 34
    top = (c("0;35", "╲  ╲  ") + c("0;34", "────════") + c("0;35", "░▒▓") + c("0;34", bar)
           + c("0;35", "▓▒░") + c("0;34", "════────") + c("0;35", "  ╱  ╱"))
    top_vis = 6 + 8 + 3 + len(bar) + 3 + 8 + 6
    bars_up, bars_down = "▁▂▃▅▇", "▇▅▃▂▁"
    mid = lambda a, b: (c("0;34", a) + " " * 6 + c("0;35", bars_up) + "   " + c("1;35", "=^.^=")
                        + "   " + c("0;35", bars_down) + " " * 6 + c("0;34", b))
    mid_vis = 3 + 6 + 5 + 3 + 5 + 3 + 5 + 6 + 3
    words = ["huawei lte", "prometheus", "grafana"]
    bot = (c("0;34", "────════") + c("0;35", "▓▒░") + "   " + c("0;35", "  ┼  ").join(c("1;37", w) for w in words)
           + "   " + c("0;35", "░▒▓") + c("0;34", "════────"))
    bot_vis = 8 + 3 + 3 + sum(map(len, words)) + 5 * (len(words) - 1) + 3 + 3 + 8

    lines = ["```ansi", "", center(top, top_vis), center(mid("╲ ╲", "╱ ╱"), mid_vis), ""]
    lines += tag()
    lines += ["", center(mid("╱ ╱", "╲ ╲"), mid_vis), center(bot, bot_vis), ""]
    lines.append(c("0;34", "═" * W))
    lines.append(row("ROUTER", "huawei b525s-23a", "PORT", ":9101/metrics", "0;35"))
    lines.append(row("ARCH", "amd64 / arm64", "IMAGE", IMAGE, "0;35"))
    lines.append(section("METRICS"))
    for name, what in METRICS:
        lines.append("  " + c("1;35", f"{name:<38}") + c("0;37", what))
    lines.append(section("ACCOUNTABLE"))
    lines.append("")
    lines.append("  " + c("1;37", "the ai helps") + c("0;35", "  ┼  ") + c("1;37", "a person reads the diff") + c("0;35", "  ┼  ") + c("1;37", "a person merges"))
    lines.append("")
    lines.append(c("0;34", "─" * W))
    left, right = "  huawei-b525-exporter.nfo", "free-kittens // purr // eof  "
    lines.append(c("2;37", left + " " * (W - len(left) - len(right)) + right))
    lines.append("```")
    lines.append("")
    lines.append(" ".join(BADGES))
    return "\n".join(lines) + "\n"


def main():
    path = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "README.md")
    readme = open(path, encoding="utf-8").read()
    # The banner is everything before the first Markdown heading.
    body = readme[readme.index("# Huawei B525 Prometheus exporter"):]
    new = banner() + "\n" + body
    if "--check" in sys.argv:
        if new != readme:
            sys.exit("README.md banner is out of date: run python3 scripts/banner.py")
        print("banner OK")
        return
    open(path, "w", encoding="utf-8").write(new)


if __name__ == "__main__":
    main()
