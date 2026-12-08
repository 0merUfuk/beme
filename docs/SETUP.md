# Be Me — guided setup

`beme setup` writes your personal working rules once and puts them where agents
read them. Dry run by default; nothing leaves your machine.

```sh
beme setup                       # interview in a terminal, shows the plan
beme setup --apply               # write it (backs up each file first)
beme setup --defaults --apply    # recommended rules, no questions
beme setup --rules-only          # enter your own rules; preview first
beme setup --rules-only --apply  # enter and install your own rules
```

If no Codex or Claude Code home directory exists, setup does not guess a
harness. Use `--harness codex`, `--harness claude-code`, or
`--harness codex,claude-code` for both; explicit
selection creates the corresponding instruction file. Dry run warns when
none is detected, and apply fails before writing. Cursor and Hermes require
manual placement of the printed rules.

## What it writes
- `<config>/rules/answers.json` — your answers, the single source of truth.
  When these change, previous answers and managed entries are backed up first.
- `<config>/rules/entries/RULE-*.md` — one Be Me entry per rule, plus
  `<config>/sources/personal-rules.yaml` (only if absent).
- A rules block inside `<!-- BEGIN beme-rules:managed -->` markers in
  `~/.claude/CLAUDE.md` and `~/.codex/AGENTS.md`, after a backup in
  `<config>/backups/`. Cursor and Hermes: the text is printed for you to place.
- It then runs `beme build` and `beme doctor`, and prints the MCP registration.
  It never edits a harness's MCP configuration.

## Let your agent run it
Any agent can do the interview for you:

1. `beme setup --print-questions` prints the questions as JSON (key, prompt,
   choices, default).
2. The agent asks the relevant questions and writes the answers to a JSON file.
   When `rules_only` is true, skip preset questions and collect `custom_rules`.
3. `beme setup --answers FILE` shows the plan; add `--apply` after you agree.

Use `"rules_only": true` in the answers JSON to render only `custom_rules`;
otherwise the chosen preset answers are included. Up to 32 custom rules are
supported, each up to 240 characters on one line. Unknown keys, empty rules,
control characters, managed-region markers and Markdown-only headings or links
are rejected before writing. This limit keeps the selected rule text intact in
a compact resolver item.
`--rules-only` is an interactive interview; an agent can instead write an
answers file, preview it, and apply that same file after user review.

Rules installed here are global for the selected harness files. Project-specific
rulesets and automatic application to other harnesses are not supported yet.

## Change or undo
- Edit `answers.json`, then `beme setup --refresh --apply`. Refresh updates
  only instruction files already carrying the managed block. To add another
  harness, select it explicitly with `--harness`.
- `beme setup --remove --apply` removes the block and restores your file's
  other content byte for byte. Your answers and entries are kept.
- Older binaries do not understand `rules_only` answers. Before downgrading,
  restore the prior answers and entries from the setup backup if needed.

## Honest limits
The block is the delivery path for harnesses that load the selected instruction
files at session start. Installation alone does not prove a harness read them.
The entries are advisory and only help when an agent calls the resolver, which
Claude Code rarely did in measurements. Whether agents then follow the rules is
not guaranteed; start a new session and ask it to list the rules to confirm they
loaded. The installed CLI does not include a transcript checker; the public
repository contains a separate synthetic evaluation helper.
