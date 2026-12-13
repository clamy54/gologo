# Changelog

## 0.1.7

- Highlighting: the primitives added in GoLogo 3.7, in French and in English: the
  integer ranges (`MERGEINTERVALS`, `INTERSECTINTERVALS`, `SUBTRACTINTERVALS`,
  `INTERVALSSIZE`, `OVERLAYINTERVALS`) and `RECORDCOSTS`.
- With GoLogo 3.7, the GoLogo window comes to the front at the first drawing
  primitive, even when it was behind the editor or minimized (Windows, macOS, and
  Linux under X11; not under Wayland). A text-only program leaves it where it is.

## 0.1.6

- Highlighting: the primitives added in GoLogo 3.6, in French and in English: the
  exact fractions (`FRACTION`, `NUMERATOR`, `DENOMINATOR`, `FRACTION?`, `DECIMAL`,
  `TOFRACTION`, `EXACTMATH`, `EXACTMATH?`) and `SOLVESYSTEM`.

## 0.1.5

- Highlighting: the primitives added in GoLogo 3.5, in French and in English, among
  them `VADD`, `VSUB`, `VMUL`, `RECORDDISTANCES`, `EDITDISTANCE`, `FIRSTTRUE`,
  `RUNNINGSUMS`, `WINDOWS`, `COMPONENTS`, `TOPOSORT`, `ALLDISTANCES`, `SPANNINGTREE`
  and the named groups (`JOIN`, `SAMEGROUP?`, `GROUPOF`, `GROUPSIZE`, `GROUPS`,
  `GROUPCOUNT`, `CLEARGROUPS`).

## 0.1.4

- Highlighting: the primitives added in GoLogo 3.4, in French and in English, among
  them `BREAK`, `CONTINUE`, `SUM`, `PRODUCT`, `RANGE`, `FIND`, the named sets
  (`SETADD`, `INSET?`…), `PAIRS`, `CARTESIAN`, `ASTARPATH`, `EXPLORED`,
  `MILLISECONDS`, `STOPWATCH`, `DURATIONTEXT`, `DURATIONHMS`, `TIME`, `DATE` and `OCT`.

## 0.1.3

- The Run button in the editor title bar works again.

## 0.1.2

- Highlighting: a music note with a sharp or flat (`RE<#`, `MI<b`) is one word, not
  the start of a comment.

## 0.1.1

- Run links: the temporary file keeps a safe name, whatever the procedure name.
- Run pressed twice quickly, or Stop pressed while GoLogo is being checked: only the
  last request starts a window.
- A window replaced by a new run no longer writes to the output panel.
- Automatic indentation and folding of `TO` / `END` blocks now work.
- Highlighting: `#` comments, `\` and `$` escapes, numbers such as `.5` and `1.`.

## 0.1.0

- Syntax highlighting of `.glg` files (French and English primitives).
- Run and Stop buttons, ▶ Run links, F5 / Shift+F5.
- Convert to Upper Case; optional upper case when saving.
- Needs GoLogo 3.2 or later, installed separately.
